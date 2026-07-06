package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
)

func serveMQTT(addr string, mem *RegisterMemory, store *EventStore) error {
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
		go handleMQTTConn(conn, mem, store)
	}
}

func handleMQTTConn(conn net.Conn, mem *RegisterMemory, store *EventStore) {
	defer conn.Close()
	remote := conn.RemoteAddr().String()
	br := bufio.NewReader(conn)
	clientID := ""
	for {
		fixed, body, err := readMQTTPacket(br)
		if err != nil {
			if err != io.EOF {
				store.Add(CaptureEvent{Protocol: "mqtt", Mode: "broker", Remote: remote, Status: "error", Error: err.Error()})
			}
			return
		}
		packetType := fixed >> 4
		switch packetType {
		case 1: // CONNECT
			clientID = mqttClientID(body)
			_, _ = conn.Write([]byte{0x20, 0x02, 0x00, 0x00})
			store.Add(CaptureEvent{Protocol: "mqtt", Mode: "broker", Direction: "connect", Remote: remote, Method: "CONNECT", Status: "ok", Note: clientID, RequestHex: spacedHex(append([]byte{fixed}, body...)), ResponseHex: "20 02 00 00"})
		case 3: // PUBLISH
			topic, payload, packetID, err := parseMQTTPublish(fixed, body)
			e := CaptureEvent{Protocol: "mqtt", Mode: "broker", Direction: "incoming", Remote: remote, Method: "PUBLISH", Path: topic, Body: string(payload), RequestHex: spacedHex(append([]byte{fixed}, body...)), Status: "ok", Note: clientID}
			if err != nil {
				e.Status = "error"
				e.Error = err.Error()
				store.Add(e)
				continue
			}
			applyMQTTRegisterTopic(topic, payload, mem, &e)
			store.Add(e)
			qos := (fixed >> 1) & 0x03
			if qos == 1 && packetID > 0 {
				ack := []byte{0x40, 0x02, byte(packetID >> 8), byte(packetID)}
				_, _ = conn.Write(ack)
			}
		case 8: // SUBSCRIBE
			pid := uint16(1)
			if len(body) >= 2 {
				pid = binary.BigEndian.Uint16(body[:2])
			}
			_, _ = conn.Write([]byte{0x90, 0x03, byte(pid >> 8), byte(pid), 0x00})
			store.Add(CaptureEvent{Protocol: "mqtt", Mode: "broker", Direction: "incoming", Remote: remote, Method: "SUBSCRIBE", Status: "ok", RequestHex: spacedHex(append([]byte{fixed}, body...)), ResponseHex: fmt.Sprintf("90 03 %02X %02X 00", byte(pid>>8), byte(pid))})
		case 12: // PINGREQ
			_, _ = conn.Write([]byte{0xD0, 0x00})
			store.Add(CaptureEvent{Protocol: "mqtt", Mode: "broker", Direction: "ping", Remote: remote, Method: "PINGREQ", Status: "ok", ResponseHex: "D0 00"})
		case 14: // DISCONNECT
			store.Add(CaptureEvent{Protocol: "mqtt", Mode: "broker", Direction: "disconnect", Remote: remote, Method: "DISCONNECT", Status: "ok"})
			return
		default:
			store.Add(CaptureEvent{Protocol: "mqtt", Mode: "broker", Direction: "incoming", Remote: remote, Method: fmt.Sprintf("packet-%d", packetType), Body: string(body), RequestHex: spacedHex(append([]byte{fixed}, body...)), Status: "ok"})
		}
	}
}

func readMQTTPacket(r *bufio.Reader) (byte, []byte, error) {
	fixed, err := r.ReadByte()
	if err != nil {
		return 0, nil, err
	}
	multiplier := 1
	remaining := 0
	for i := 0; i < 4; i++ {
		b, err := r.ReadByte()
		if err != nil {
			return 0, nil, err
		}
		remaining += int(b&127) * multiplier
		if b&128 == 0 {
			break
		}
		multiplier *= 128
		if i == 3 {
			return 0, nil, fmt.Errorf("bad mqtt remaining length")
		}
	}
	if remaining > maxCaptureBody {
		return 0, nil, fmt.Errorf("mqtt packet too large")
	}
	body := make([]byte, remaining)
	_, err = io.ReadFull(r, body)
	return fixed, body, err
}

func mqttClientID(body []byte) string {
	if len(body) < 12 {
		return ""
	}
	p := 0
	if len(body) < 2 {
		return ""
	}
	protoLen := int(binary.BigEndian.Uint16(body[p:]))
	p += 2 + protoLen
	if len(body) < p+4 {
		return ""
	}
	p += 4 // level, flags, keepalive
	if len(body) < p+2 {
		return ""
	}
	idLen := int(binary.BigEndian.Uint16(body[p:]))
	p += 2
	if len(body) < p+idLen {
		return ""
	}
	return string(body[p : p+idLen])
}

func parseMQTTPublish(fixed byte, body []byte) (string, []byte, uint16, error) {
	if len(body) < 2 {
		return "", nil, 0, fmt.Errorf("bad publish body")
	}
	l := int(binary.BigEndian.Uint16(body[:2]))
	if len(body) < 2+l {
		return "", nil, 0, fmt.Errorf("bad topic length")
	}
	topic := string(body[2 : 2+l])
	pos := 2 + l
	qos := (fixed >> 1) & 0x03
	packetID := uint16(0)
	if qos > 0 {
		if len(body) < pos+2 {
			return "", nil, 0, fmt.Errorf("missing packet id")
		}
		packetID = binary.BigEndian.Uint16(body[pos:])
		pos += 2
	}
	return topic, body[pos:], packetID, nil
}

func applyMQTTRegisterTopic(topic string, payload []byte, mem *RegisterMemory, e *CaptureEvent) {
	parts := strings.Split(strings.Trim(topic, "/"), "/")
	if len(parts) < 5 || parts[0] != "protoscope" || parts[1] != "register" {
		return
	}
	op, typ, addrRaw := parts[2], parts[3], parts[4]
	addr, err := parseUint16(addrRaw)
	if err != nil {
		e.Status = "error"
		e.Error = err.Error()
		return
	}
	switch op {
	case "set", "write":
		vals, err := parseValues(string(payload))
		if err != nil {
			e.Status = "error"
			e.Error = err.Error()
			return
		}
		k, err := mem.SetMany(typ, addr, vals, "mqtt")
		if err != nil {
			e.Status = "error"
			e.Error = err.Error()
			return
		}
		e.Direction = "write"
		e.RegisterType = k
		e.Address = int(addr)
		e.Quantity = len(vals)
		e.Values = valuesToStrings(vals)
	case "get", "read":
		qty := uint16(1)
		if len(parts) > 5 {
			if q, err := strconv.ParseUint(parts[5], 10, 16); err == nil {
				qty = uint16(q)
			}
		}
		k, vals, err := mem.GetMany(typ, addr, qty)
		if err != nil {
			e.Status = "error"
			e.Error = err.Error()
			return
		}
		e.Direction = "read"
		e.RegisterType = k
		e.Address = int(addr)
		e.Quantity = len(vals)
		e.Values = valuesToStrings(vals)
		e.ResponseBody = joinUint16(vals, ",")
	}
}
