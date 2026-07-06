package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func sinkHTTPHandler(store *EventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := readLimitedBody(r.Body)
		headers, _ := json.Marshal(r.Header)
		status := 200
		if raw := r.URL.Query().Get("status"); raw != "" {
			if n, err := strconvAtoi(raw); err == nil && n >= 100 && n <= 599 {
				status = n
			}
		}
		reply := r.URL.Query().Get("reply")
		if reply == "" {
			reply = "ok"
		}
		e := CaptureEvent{Protocol: "http", Mode: "receiver", Direction: "incoming", Remote: r.RemoteAddr, Method: r.Method, Path: r.URL.String(), Headers: string(headers), Body: string(body), StatusCode: status, Status: "ok", ResponseBody: reply}
		if status >= 400 {
			e.Status = "error"
		}
		store.Add(e)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}
}

type HTTPSendRequest struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

func apiHTTPSendHandler(store *EventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST required", http.StatusMethodNotAllowed)
			return
		}
		var spec HTTPSendRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, maxCaptureBody)).Decode(&spec); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		event, body, code, err := doOutgoingHTTP(spec, r.RemoteAddr)
		store.Add(event)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		writeJSON(w, map[string]any{"ok": true, "status": code, "body": body})
	}
}

func doOutgoingHTTP(spec HTTPSendRequest, remote string) (CaptureEvent, string, int, error) {
	started := time.Now()
	method := strings.ToUpper(strings.TrimSpace(spec.Method))
	if method == "" {
		method = http.MethodGet
	}
	e := CaptureEvent{Protocol: "http", Mode: "client", Direction: "outgoing", Remote: remote, Target: spec.URL, Method: method, Body: spec.Body, Status: "ok"}
	req, err := http.NewRequest(method, spec.URL, strings.NewReader(spec.Body))
	if err != nil {
		e.Status = "error"
		e.Error = err.Error()
		return e, "", 0, err
	}
	for k, v := range spec.Headers {
		req.Header.Set(k, v)
	}
	if req.Header.Get("Content-Type") == "" && spec.Body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	headers, _ := json.Marshal(req.Header)
	e.Headers = string(headers)
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		e.Status = "error"
		e.Error = err.Error()
		e.DurationMs = time.Since(started).Milliseconds()
		return e, "", 0, err
	}
	defer resp.Body.Close()
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, maxCaptureBody))
	e.StatusCode = resp.StatusCode
	e.ResponseBody = string(bodyBytes)
	e.DurationMs = time.Since(started).Milliseconds()
	if resp.StatusCode >= 400 {
		e.Status = "error"
		e.Error = resp.Status
	}
	return e, string(bodyBytes), resp.StatusCode, nil
}

func proxyHTTPHandler(store *EventStore, defaultUpstream string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		incomingBody := readLimitedBody(r.Body)
		target := r.URL.Query().Get("target")
		if target == "" {
			target = defaultUpstream
		}
		if target == "" {
			http.Error(w, "target query or HTTP_UPSTREAM required", http.StatusBadRequest)
			store.Add(CaptureEvent{Protocol: "http", Mode: "proxy", Direction: "incoming", Remote: r.RemoteAddr, Method: r.Method, Path: r.URL.String(), Body: string(incomingBody), Status: "error", Error: "missing target"})
			return
		}
		outURL := buildProxyTargetURL(target, strings.TrimPrefix(r.URL.Path, "/proxy"), r.URL.RawQuery)
		outReq, err := http.NewRequest(r.Method, outURL, bytes.NewReader(incomingBody))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		copyHTTPHeaders(outReq.Header, r.Header)
		resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(outReq)
		e := CaptureEvent{Protocol: "http", Mode: "proxy", Direction: "in/out", Remote: r.RemoteAddr, Target: outURL, Method: r.Method, Path: r.URL.String(), Body: string(incomingBody), Status: "ok"}
		if err != nil {
			e.Status = "error"
			e.Error = err.Error()
			e.DurationMs = time.Since(started).Milliseconds()
			store.Add(e)
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxCaptureBody))
		for k, vv := range resp.Header {
			for _, v := range vv {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(respBody)
		e.StatusCode = resp.StatusCode
		e.ResponseBody = string(respBody)
		e.DurationMs = time.Since(started).Milliseconds()
		if resp.StatusCode >= 400 {
			e.Status = "error"
			e.Error = resp.Status
		}
		store.Add(e)
	}
}

func buildProxyTargetURL(base, path, rawQuery string) string {
	q := stripQueryParam(rawQuery, "target")
	if strings.HasSuffix(base, "/") && strings.HasPrefix(path, "/") {
		base = strings.TrimRight(base, "/")
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	out := base + path
	if q != "" {
		out += "?" + q
	}
	return out
}

func stripQueryParam(raw, name string) string {
	if raw == "" {
		return ""
	}
	parts := strings.Split(raw, "&")
	out := parts[:0]
	prefix := name + "="
	for _, p := range parts {
		if p == name || strings.HasPrefix(p, prefix) {
			continue
		}
		out = append(out, p)
	}
	return strings.Join(out, "&")
}

func strconvAtoi(s string) (int, error) { return strconv.Atoi(s) }
