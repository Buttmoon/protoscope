package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

func serveRawTCP(addr string, mem *RegisterMemory, store *EventStore) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer ln.Close()
	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}
		go handleRawTCP(conn, mem, store)
	}
}

func handleRawTCP(conn net.Conn, mem *RegisterMemory, store *EventStore) {
	defer conn.Close()
	remote := conn.RemoteAddr().String()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Minute))
	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			line = strings.TrimSpace(line)
			resp, event := handleTCPLine(line, remote, mem)
			_, writeErr := conn.Write(resp)
			if writeErr != nil {
				event.Status = "error"
				event.Error = writeErr.Error()
			}
			store.Add(event)
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return
			}
			store.Add(CaptureEvent{Protocol: "tcp", Mode: "register", Remote: remote, Status: "error", Error: err.Error()})
			return
		}
	}
}

func handleTCPLine(line, remote string, mem *RegisterMemory) ([]byte, CaptureEvent) {
	upper := strings.ToUpper(line)
	e := CaptureEvent{Protocol: "tcp", Mode: "register", Remote: remote, Body: line, RequestHex: spacedHex([]byte(line)), Status: "ok"}
	parts := strings.Fields(line)
	if len(parts) == 0 {
		resp := []byte("ERR empty command\n")
		e.Status = "error"
		e.Error = "empty command"
		e.ResponseBody = string(resp)
		e.ResponseHex = spacedHex(resp)
		return resp, e
	}
	switch strings.ToUpper(parts[0]) {
	case "SET":
		if len(parts) < 4 {
			return tcpErr(e, "usage: SET holding 100 42 [43 ...]")
		}
		addr64, err := strconv.ParseUint(parts[2], 10, 16)
		if err != nil {
			return tcpErr(e, "bad addr")
		}
		vals := make([]uint16, 0, len(parts)-3)
		for _, p := range parts[3:] {
			v, err := parseUint16(p)
			if err != nil {
				return tcpErr(e, "bad value: "+p)
			}
			vals = append(vals, v)
		}
		k, err := mem.SetMany(parts[1], uint16(addr64), vals, "tcp:"+remote)
		if err != nil {
			return tcpErr(e, err.Error())
		}
		resp := []byte(fmt.Sprintf("OK SET %s %d %s\n", k, addr64, joinUint16(vals, ",")))
		e.Direction = "write"
		e.RegisterType = k
		e.Address = int(addr64)
		e.Quantity = len(vals)
		e.Values = valuesToStrings(vals)
		e.ResponseBody = string(resp)
		e.ResponseHex = spacedHex(resp)
		return resp, e
	case "GET":
		if len(parts) < 3 {
			return tcpErr(e, "usage: GET holding 100 [qty]")
		}
		addr64, err := strconv.ParseUint(parts[2], 10, 16)
		if err != nil {
			return tcpErr(e, "bad addr")
		}
		qty := uint16(1)
		if len(parts) >= 4 {
			qty, err = parseUint16(parts[3])
			if err != nil {
				return tcpErr(e, "bad qty")
			}
		}
		k, vals, err := mem.GetMany(parts[1], uint16(addr64), qty)
		if err != nil {
			return tcpErr(e, err.Error())
		}
		resp := []byte(fmt.Sprintf("OK GET %s %d %s\n", k, addr64, joinUint16(vals, ",")))
		e.Direction = "read"
		e.RegisterType = k
		e.Address = int(addr64)
		e.Quantity = len(vals)
		e.Values = valuesToStrings(vals)
		e.ResponseBody = string(resp)
		e.ResponseHex = spacedHex(resp)
		return resp, e
	case "DUMP":
		b, _ := json.Marshal(mem.Snapshot())
		resp := append(b, '\n')
		e.Direction = "read"
		e.ResponseBody = string(resp)
		e.ResponseHex = spacedHex(resp)
		return resp, e
	case "HELP":
		resp := []byte("Commands: SET <holding|input|coil|discrete> <addr> <v...>; GET <type> <addr> [qty]; DUMP; HELP\n")
		e.ResponseBody = string(resp)
		e.ResponseHex = spacedHex(resp)
		return resp, e
	default:
		if strings.HasPrefix(upper, "GET ") || strings.HasPrefix(upper, "SET ") {
			return tcpErr(e, "bad command")
		}
		resp := []byte("OK\n")
		e.Mode = "sink"
		e.Note = "Raw TCP receiver captured bytes and returned OK. Use HELP for register commands."
		e.ResponseBody = string(resp)
		e.ResponseHex = spacedHex(resp)
		return resp, e
	}
}

func tcpErr(e CaptureEvent, msg string) ([]byte, CaptureEvent) {
	resp := []byte("ERR " + msg + "\n")
	e.Status = "error"
	e.Error = msg
	e.ResponseBody = string(resp)
	e.ResponseHex = spacedHex(resp)
	return resp, e
}
