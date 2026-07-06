package main

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type RegisterWriteRequest struct {
	Type   string   `json:"type"`
	Addr   uint16   `json:"addr"`
	Value  *uint16  `json:"value,omitempty"`
	Values []uint16 `json:"values,omitempty"`
	Source string   `json:"source,omitempty"`
}

type RegisterReadRequest struct {
	Type string `json:"type"`
	Addr uint16 `json:"addr"`
	Qty  uint16 `json:"qty"`
}

func apiEventsHandler(store *EventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { writeJSON(w, store.List()) }
}

func apiStatsHandler(store *EventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { writeJSON(w, store.Stats()) }
}

func apiHealthHandler() http.HandlerFunc {
	started := time.Now()
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "service": "protoscope", "uptime_ms": time.Since(started).Milliseconds()})
	}
}

func apiConfigHandler(cfg Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{
			"web_addr": cfg.WebAddr, "modbus_addr": cfg.ModbusAddr, "tcp_sink_addr": cfg.RawTCPAddr,
			"udp_addr": cfg.UDPAddr, "mqtt_addr": cfg.MQTTAddr, "net_rpc_addr": cfg.RPCAddr,
			"grpc_addr": cfg.GRPCAddr, "modbus_upstream": cfg.ModbusUpstream, "http_upstream": cfg.HTTPUpstream,
			"state_file": cfg.StateFile, "ring_size": cfg.RingSize, "ui_default_lang": cfg.UIDefaultLang,
			"ui_languages": []string{"en", "ru", "de", "es", "fr", "pt", "zh"},
			"protocols":    []string{"modbus", "http", "tcp", "udp", "mqtt", "websocket", "sse", "json-rpc", "net-rpc", "grpc", "soap-xml", "graphql-like"},
		})
	}
}

func apiExportJSONHandler(store *EventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=protoscope-events.json")
		_ = json.NewEncoder(w).Encode(store.List())
	}
}

func apiExportCSVHandler(store *EventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=protoscope-events.csv")
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"id", "timestamp", "protocol", "mode", "direction", "remote", "target", "method", "path", "function", "type", "address", "quantity", "values", "status", "status_code", "duration_ms", "error"})
		for _, e := range store.List() {
			_ = cw.Write([]string{strconv.FormatInt(e.ID, 10), e.Timestamp, e.Protocol, e.Mode, e.Direction, e.Remote, e.Target, e.Method, e.Path, e.Function, e.RegisterType, strconv.Itoa(e.Address), strconv.Itoa(e.Quantity), strings.Join(e.Values, "|"), e.Status, strconv.Itoa(e.StatusCode), strconv.FormatInt(e.DurationMs, 10), e.Error})
		}
		cw.Flush()
	}
}

func apiClearHandler(store *EventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST required", http.StatusMethodNotAllowed)
			return
		}
		store.Clear()
		writeJSON(w, map[string]any{"ok": true})
	}
}

func apiRegistersHandler(mem *RegisterMemory, store *EventStore, protocol string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		source := protocol
		if s := r.URL.Query().Get("source"); s != "" {
			source = protocol + ":" + s
		}
		switch r.Method {
		case http.MethodGet:
			kind := r.URL.Query().Get("type")
			addrRaw := r.URL.Query().Get("addr")
			if addrRaw == "" {
				writeJSON(w, mem.Snapshot())
				return
			}
			addr, err := parseUint16(addrRaw)
			if err != nil {
				http.Error(w, "bad addr", http.StatusBadRequest)
				return
			}
			qty := uint16(1)
			if q := r.URL.Query().Get("qty"); q != "" {
				v, err := parseUint16(q)
				if err != nil {
					http.Error(w, "bad qty", http.StatusBadRequest)
					return
				}
				qty = v
			}
			k, values, err := mem.GetMany(kind, addr, qty)
			event := CaptureEvent{Protocol: protocol, Mode: "api", Direction: "read", Remote: r.RemoteAddr, RegisterType: k, Address: int(addr), Quantity: len(values), Values: valuesToStrings(values), Method: r.Method, Path: r.URL.String(), Status: "ok"}
			if err != nil {
				event.Status = "error"
				event.Error = err.Error()
				store.Add(event)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			store.Add(event)
			writeJSON(w, map[string]any{"ok": true, "type": k, "addr": addr, "qty": qty, "values": values})
		case http.MethodPost, http.MethodPut, http.MethodPatch:
			req, err := parseRegisterWrite(r)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if req.Source == "" {
				req.Source = source
			}
			k, err := mem.SetMany(req.Type, req.Addr, req.Values, req.Source)
			event := CaptureEvent{Protocol: protocol, Mode: "api", Direction: "write", Remote: r.RemoteAddr, RegisterType: k, Address: int(req.Addr), Quantity: len(req.Values), Values: valuesToStrings(req.Values), Method: r.Method, Path: r.URL.String(), Status: "ok"}
			if err != nil {
				event.Status = "error"
				event.Error = err.Error()
				store.Add(event)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			store.Add(event)
			writeJSON(w, map[string]any{"ok": true, "type": k, "addr": req.Addr, "values": req.Values})
		default:
			http.Error(w, "GET/POST/PUT/PATCH required", http.StatusMethodNotAllowed)
		}
	}
}

func parseRegisterWrite(r *http.Request) (RegisterWriteRequest, error) {
	var req RegisterWriteRequest
	if strings.Contains(strings.ToLower(r.Header.Get("Content-Type")), "json") {
		body := readLimitedBody(r.Body)
		if len(strings.TrimSpace(string(body))) > 0 {
			if err := json.Unmarshal(body, &req); err != nil {
				return req, err
			}
		}
	}
	q := r.URL.Query()
	if req.Type == "" {
		req.Type = q.Get("type")
	}
	if req.Addr == 0 && q.Get("addr") != "" {
		v, err := parseUint16(q.Get("addr"))
		if err != nil {
			return req, err
		}
		req.Addr = v
	}
	if q.Get("source") != "" {
		req.Source = q.Get("source")
	}
	if len(req.Values) == 0 && req.Value != nil {
		req.Values = []uint16{*req.Value}
	}
	if len(req.Values) == 0 && q.Get("values") != "" {
		vals, err := parseValues(q.Get("values"))
		if err != nil {
			return req, err
		}
		req.Values = vals
	}
	if len(req.Values) == 0 && q.Get("value") != "" {
		v, err := parseUint16(q.Get("value"))
		if err != nil {
			return req, err
		}
		req.Values = []uint16{v}
	}
	if len(req.Values) == 0 {
		return req, http.ErrMissingFile
	}
	return req, nil
}
