package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/rpc"
)

func jsonRPCHandler(mem *RegisterMemory, store *EventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST required", http.StatusMethodNotAllowed)
			return
		}
		body := readLimitedBody(r.Body)
		var req struct {
			JSONRPC string          `json:"jsonrpc"`
			Method  string          `json:"method"`
			Params  json.RawMessage `json:"params"`
			ID      any             `json:"id"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		result, rpcErr, event := executeRegisterRPC(req.Method, req.Params, mem, "json-rpc")
		event.Protocol = "rpc"
		event.Mode = "json-rpc"
		event.Remote = r.RemoteAddr
		event.Method = req.Method
		event.Body = string(body)
		resp := map[string]any{"jsonrpc": "2.0", "id": req.ID}
		if rpcErr != nil {
			resp["error"] = map[string]any{"code": -32000, "message": rpcErr.Error()}
			event.Status = "error"
			event.Error = rpcErr.Error()
		} else {
			resp["result"] = result
		}
		respBody, _ := json.Marshal(resp)
		event.ResponseBody = string(respBody)
		store.Add(event)
		writeJSON(w, resp)
	}
}

func grpcLikeHandler(mem *RegisterMemory, store *EventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := readLimitedBody(r.Body)
		method := stringsTrimPrefix(r.URL.Path, "/grpc/")
		mapped := map[string]string{
			"registers.RegisterService/Set": "register.set", "registers.RegisterService/Get": "register.get", "registers.RegisterService/SetMany": "register.setMany", "registers.RegisterService/Snapshot": "register.snapshot",
			"protoscope.registers.v1.RegisterService/Set": "register.set", "protoscope.registers.v1.RegisterService/Get": "register.get", "protoscope.registers.v1.RegisterService/SetMany": "register.setMany", "protoscope.registers.v1.RegisterService/Snapshot": "register.snapshot",
		}
		rpcMethod := mapped[method]
		if rpcMethod == "" {
			rpcMethod = method
		}
		result, rpcErr, event := executeRegisterRPC(rpcMethod, body, mem, "grpc-like")
		event.Protocol = "grpc"
		event.Mode = "grpc-like-json"
		event.Remote = r.RemoteAddr
		event.Method = method
		event.Path = r.URL.String()
		event.Body = string(body)
		resp := map[string]any{"ok": rpcErr == nil, "method": method}
		if rpcErr != nil {
			resp["error"] = rpcErr.Error()
			event.Status = "error"
			event.Error = rpcErr.Error()
		} else {
			resp["result"] = result
		}
		respBody, _ := json.Marshal(resp)
		event.ResponseBody = string(respBody)
		store.Add(event)
		writeJSON(w, resp)
	}
}

func executeRegisterRPC(method string, params json.RawMessage, mem *RegisterMemory, source string) (any, error, CaptureEvent) {
	event := CaptureEvent{Status: "ok"}
	switch method {
	case "register.set", "register.setMany", "Set", "SetMany":
		var req RegisterWriteRequest
		if len(bytes.TrimSpace(params)) > 0 {
			if err := json.Unmarshal(params, &req); err != nil {
				return nil, err, event
			}
		}
		if len(req.Values) == 0 && req.Value != nil {
			req.Values = []uint16{*req.Value}
		}
		k, err := mem.SetMany(req.Type, req.Addr, req.Values, source)
		if err != nil {
			return nil, err, event
		}
		event.Direction = "write"
		event.RegisterType = k
		event.Address = int(req.Addr)
		event.Quantity = len(req.Values)
		event.Values = valuesToStrings(req.Values)
		return map[string]any{"ok": true, "type": k, "addr": req.Addr, "values": req.Values}, nil, event
	case "register.get", "Get":
		var req RegisterReadRequest
		if len(bytes.TrimSpace(params)) > 0 {
			if err := json.Unmarshal(params, &req); err != nil {
				return nil, err, event
			}
		}
		k, values, err := mem.GetMany(req.Type, req.Addr, req.Qty)
		if err != nil {
			return nil, err, event
		}
		event.Direction = "read"
		event.RegisterType = k
		event.Address = int(req.Addr)
		event.Quantity = len(values)
		event.Values = valuesToStrings(values)
		return map[string]any{"ok": true, "type": k, "addr": req.Addr, "qty": len(values), "values": values}, nil, event
	case "register.snapshot", "Snapshot":
		event.Direction = "read"
		return mem.Snapshot(), nil, event
	default:
		return nil, fmt.Errorf("unknown rpc method: %s", method), event
	}
}

type RPCService struct {
	mem   *RegisterMemory
	store *EventStore
}
type RPCWriteArgs struct {
	Type   string
	Addr   uint16
	Value  uint16
	Values []uint16
	Source string
}
type RPCReadArgs struct {
	Type string
	Addr uint16
	Qty  uint16
}
type RPCReadReply struct {
	OK       bool
	Type     string
	Addr     uint16
	Qty      int
	Values   []uint16
	Snapshot map[string]map[string]RegisterCell
	Error    string
}

func serveRPC(addr string, mem *RegisterMemory, store *EventStore) error {
	svc := &RPCService{mem: mem, store: store}
	server := rpc.NewServer()
	if err := server.RegisterName("Registers", svc); err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.Handle(rpc.DefaultRPCPath, server)
	mux.Handle(rpc.DefaultDebugPath, server)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	log.Printf("net/rpc: http://0.0.0.0%s%s", addr, rpc.DefaultRPCPath)
	return http.Serve(ln, mux)
}

func (s *RPCService) Set(args RPCWriteArgs, reply *RPCReadReply) error {
	values := args.Values
	if len(values) == 0 {
		values = []uint16{args.Value}
	}
	source := args.Source
	if source == "" {
		source = "net-rpc"
	}
	k, err := s.mem.SetMany(args.Type, args.Addr, values, source)
	e := CaptureEvent{Protocol: "rpc", Mode: "net-rpc", Direction: "write", Method: "Registers.Set", RegisterType: k, Address: int(args.Addr), Quantity: len(values), Values: valuesToStrings(values), Status: "ok"}
	if err != nil {
		e.Status = "error"
		e.Error = err.Error()
		s.store.Add(e)
		reply.OK = false
		reply.Error = err.Error()
		return err
	}
	s.store.Add(e)
	reply.OK = true
	reply.Type = k
	reply.Addr = args.Addr
	reply.Values = values
	return nil
}

func (s *RPCService) Get(args RPCReadArgs, reply *RPCReadReply) error {
	k, values, err := s.mem.GetMany(args.Type, args.Addr, args.Qty)
	e := CaptureEvent{Protocol: "rpc", Mode: "net-rpc", Direction: "read", Method: "Registers.Get", RegisterType: k, Address: int(args.Addr), Quantity: len(values), Values: valuesToStrings(values), Status: "ok"}
	if err != nil {
		e.Status = "error"
		e.Error = err.Error()
		s.store.Add(e)
		reply.OK = false
		reply.Error = err.Error()
		return err
	}
	s.store.Add(e)
	reply.OK = true
	reply.Type = k
	reply.Addr = args.Addr
	reply.Qty = len(values)
	reply.Values = values
	return nil
}

func (s *RPCService) Snapshot(_ struct{}, reply *RPCReadReply) error {
	reply.OK = true
	reply.Snapshot = s.mem.Snapshot()
	s.store.Add(CaptureEvent{Protocol: "rpc", Mode: "net-rpc", Direction: "read", Method: "Registers.Snapshot", Status: "ok"})
	return nil
}

func stringsTrimPrefix(s, prefix string) string {
	if len(s) >= len(prefix) && s[:len(prefix)] == prefix {
		return s[len(prefix):]
	}
	return s
}
