package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

type soapEnvelope struct {
	XMLName xml.Name
	Body    soapBody `xml:"Body"`
}
type soapBody struct {
	Content []byte `xml:",innerxml"`
}

type XMLRegisterCommand struct {
	XMLName xml.Name
	Type    string `xml:"type,attr"`
	AddrRaw string `xml:"addr,attr"`
	QtyRaw  string `xml:"qty,attr"`
	Values  string `xml:"values,attr"`
	Value   string `xml:"value,attr"`
}

type XMLRegisterResponse struct {
	XMLName   xml.Name `xml:"Response"`
	OK        bool     `xml:"ok,attr"`
	Operation string   `xml:"operation,attr,omitempty"`
	Type      string   `xml:"type,attr,omitempty"`
	Addr      uint16   `xml:"addr,attr,omitempty"`
	Values    string   `xml:"values,omitempty"`
	Captured  bool     `xml:"captured,attr,omitempty"`
	Node      string   `xml:"node,attr,omitempty"`
}

func soapXMLHandler(mem *RegisterMemory, store *EventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := readLimitedBody(r.Body)
		event := CaptureEvent{Protocol: "soap-xml", Mode: "receiver", Direction: "incoming", Remote: r.RemoteAddr, Method: r.Method, Path: r.URL.String(), Body: string(body), RequestHex: spacedHex(body), Status: "ok"}
		payload := body
		var env soapEnvelope
		if xml.Unmarshal(body, &env) == nil && len(env.Body.Content) > 0 {
			payload = env.Body.Content
		}
		result, err := executeXMLCommand(payload, mem)
		if err != nil {
			event.Status = "error"
			event.Error = err.Error()
			store.Add(event)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		resp, _ := xml.MarshalIndent(result, "", "  ")
		event.ResponseBody = string(resp)
		store.Add(event)
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		_, _ = w.Write(resp)
	}
}

func executeXMLCommand(payload []byte, mem *RegisterMemory) (XMLRegisterResponse, error) {
	var cmd XMLRegisterCommand
	if err := xml.Unmarshal(payload, &cmd); err != nil {
		return XMLRegisterResponse{}, err
	}
	name := strings.ToLower(cmd.XMLName.Local)
	switch name {
	case "setregister", "set", "write", "writeregister":
		addr, err := parseUint16(cmd.AddrRaw)
		if err != nil {
			return XMLRegisterResponse{}, err
		}
		rawVals := cmd.Values
		if rawVals == "" {
			rawVals = cmd.Value
		}
		vals, err := parseValues(rawVals)
		if err != nil {
			return XMLRegisterResponse{}, err
		}
		k, err := mem.SetMany(cmd.Type, addr, vals, "soap-xml")
		if err != nil {
			return XMLRegisterResponse{}, err
		}
		return XMLRegisterResponse{OK: true, Operation: "set", Type: k, Addr: addr, Values: joinUint16(vals, ",")}, nil
	case "getregister", "get", "read", "readregister":
		addr, err := parseUint16(cmd.AddrRaw)
		if err != nil {
			return XMLRegisterResponse{}, err
		}
		qty := uint16(1)
		if cmd.QtyRaw != "" {
			qty, err = parseUint16(cmd.QtyRaw)
			if err != nil {
				return XMLRegisterResponse{}, err
			}
		}
		k, vals, err := mem.GetMany(cmd.Type, addr, qty)
		if err != nil {
			return XMLRegisterResponse{}, err
		}
		return XMLRegisterResponse{OK: true, Operation: "get", Type: k, Addr: addr, Values: joinUint16(vals, ",")}, nil
	default:
		return XMLRegisterResponse{OK: true, Captured: true, Node: cmd.XMLName.Local}, nil
	}
}

func graphQLHandler(mem *RegisterMemory, store *EventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST required", http.StatusMethodNotAllowed)
			return
		}
		body := readLimitedBody(r.Body)
		var req struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		result, err := executeGraphQLLike(req.Query, req.Variables, mem)
		event := CaptureEvent{Protocol: "graphql", Mode: "http-json", Direction: "incoming", Remote: r.RemoteAddr, Method: "POST", Path: r.URL.String(), Body: string(body), Status: "ok"}
		if err != nil {
			event.Status = "error"
			event.Error = err.Error()
			store.Add(event)
			writeJSON(w, map[string]any{"errors": []map[string]string{{"message": err.Error()}}})
			return
		}
		resp := map[string]any{"data": result}
		rb, _ := json.Marshal(resp)
		event.ResponseBody = string(rb)
		store.Add(event)
		writeJSON(w, resp)
	}
}

func executeGraphQLLike(query string, vars map[string]any, mem *RegisterMemory) (map[string]any, error) {
	q := strings.ToLower(query)
	if strings.Contains(q, "snapshot") {
		return map[string]any{"snapshot": mem.Snapshot()}, nil
	}
	typ := stringVar(vars, "type", "holding")
	addr := uint16Var(vars, "addr", 0)
	if strings.Contains(q, "setregister") || strings.Contains(q, "writeregister") {
		vals := uint16SliceVar(vars, "values")
		if len(vals) == 0 {
			vals = []uint16{uint16Var(vars, "value", 0)}
		}
		k, err := mem.SetMany(typ, addr, vals, "graphql")
		if err != nil {
			return nil, err
		}
		return map[string]any{"setRegister": map[string]any{"ok": true, "type": k, "addr": addr, "values": vals}}, nil
	}
	if strings.Contains(q, "getregister") || strings.Contains(q, "readregister") {
		qty := uint16Var(vars, "qty", 1)
		k, vals, err := mem.GetMany(typ, addr, qty)
		if err != nil {
			return nil, err
		}
		return map[string]any{"getRegister": map[string]any{"ok": true, "type": k, "addr": addr, "values": vals}}, nil
	}
	// Also support inline examples like: { getRegister(type:"holding", addr:100, qty:1) }
	if strings.Contains(q, "register") {
		if m := regexp.MustCompile(`addr\s*:\s*(\d+)`).FindStringSubmatch(query); len(m) == 2 {
			if v, err := parseUint16(m[1]); err == nil {
				addr = v
			}
		}
		if m := regexp.MustCompile(`qty\s*:\s*(\d+)`).FindStringSubmatch(query); len(m) == 2 {
			if v, err := parseUint16(m[1]); err == nil {
				_, vals, _ := mem.GetMany(typ, addr, v)
				return map[string]any{"register": vals}, nil
			}
		}
	}
	return nil, fmt.Errorf("supported operations: snapshot, setRegister, getRegister")
}

func stringVar(vars map[string]any, key, def string) string {
	if v, ok := vars[key].(string); ok && v != "" {
		return v
	}
	return def
}
func uint16Var(vars map[string]any, key string, def uint16) uint16 {
	switch v := vars[key].(type) {
	case float64:
		return uint16(v)
	case int:
		return uint16(v)
	case string:
		if n, err := parseUint16(v); err == nil {
			return n
		}
	}
	return def
}
func uint16SliceVar(vars map[string]any, key string) []uint16 {
	arr, ok := vars[key].([]any)
	if !ok {
		return nil
	}
	out := make([]uint16, 0, len(arr))
	for _, x := range arr {
		switch v := x.(type) {
		case float64:
			out = append(out, uint16(v))
		case string:
			if n, err := parseUint16(v); err == nil {
				out = append(out, n)
			}
		}
	}
	return out
}
