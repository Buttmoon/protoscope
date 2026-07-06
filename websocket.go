package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
)

func webSocketHandler(mem *RegisterMemory, store *EventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.ToLower(r.Header.Get("Upgrade")) != "websocket" {
			http.Error(w, "websocket upgrade required", http.StatusBadRequest)
			return
		}
		key := r.Header.Get("Sec-WebSocket-Key")
		if key == "" {
			http.Error(w, "missing Sec-WebSocket-Key", http.StatusBadRequest)
			return
		}
		hj, ok := w.(http.Hijacker)
		if !ok {
			http.Error(w, "hijack unsupported", http.StatusInternalServerError)
			return
		}
		conn, rw, err := hj.Hijack()
		if err != nil {
			return
		}
		accept := websocketAccept(key)
		_, _ = fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", accept)
		_ = rw.Flush()
		go handleWebSocketConn(conn, r.RemoteAddr, mem, store)
	}
}

func websocketAccept(key string) string {
	h := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	return base64.StdEncoding.EncodeToString(h[:])
}

func handleWebSocketConn(conn net.Conn, remote string, mem *RegisterMemory, store *EventStore) {
	defer conn.Close()
	br := bufio.NewReader(conn)
	_ = websocketWriteText(conn, "ProtocolScope WebSocket ready. Use SET/GET/DUMP/HELP.")
	store.Add(CaptureEvent{Protocol: "websocket", Mode: "server", Direction: "connect", Remote: remote, Status: "ok"})
	for {
		opcode, payload, err := websocketReadFrame(br)
		if err != nil {
			if err != io.EOF {
				store.Add(CaptureEvent{Protocol: "websocket", Mode: "server", Direction: "incoming", Remote: remote, Status: "error", Error: err.Error()})
			}
			return
		}
		if opcode == 0x8 {
			return
		}
		if opcode == 0x9 {
			_ = websocketWriteFrame(conn, 0xA, payload)
			continue
		}
		if opcode != 0x1 && opcode != 0x2 {
			continue
		}
		line := strings.TrimSpace(string(payload))
		resp, event := handleTCPLine(line, remote, mem)
		event.Protocol = "websocket"
		event.Mode = "server"
		event.Remote = remote
		event.Body = line
		event.RequestHex = spacedHex(payload)
		event.ResponseBody = string(resp)
		event.ResponseHex = spacedHex(resp)
		store.Add(event)
		_ = websocketWriteText(conn, string(resp))
	}
}

func websocketReadFrame(r *bufio.Reader) (byte, []byte, error) {
	h1, err := r.ReadByte()
	if err != nil {
		return 0, nil, err
	}
	h2, err := r.ReadByte()
	if err != nil {
		return 0, nil, err
	}
	opcode := h1 & 0x0F
	masked := h2&0x80 != 0
	length := uint64(h2 & 0x7F)
	if length == 126 {
		var b [2]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(b[:]))
	}
	if length == 127 {
		var b [8]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return 0, nil, err
		}
		length = binary.BigEndian.Uint64(b[:])
	}
	if length > maxCaptureBody {
		return 0, nil, fmt.Errorf("websocket frame too large")
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(r, mask[:]); err != nil {
			return 0, nil, err
		}
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(r, payload); err != nil {
		return 0, nil, err
	}
	if masked {
		for i := range payload {
			payload[i] ^= mask[i%4]
		}
	}
	return opcode, payload, nil
}

func websocketWriteText(conn net.Conn, text string) error {
	return websocketWriteFrame(conn, 0x1, []byte(text))
}

func websocketWriteFrame(conn net.Conn, opcode byte, payload []byte) error {
	hdr := []byte{0x80 | opcode}
	l := len(payload)
	switch {
	case l < 126:
		hdr = append(hdr, byte(l))
	case l <= 65535:
		hdr = append(hdr, 126, byte(l>>8), byte(l))
	default:
		hdr = append(hdr, 127, 0, 0, 0, 0, byte(l>>24), byte(l>>16), byte(l>>8), byte(l))
	}
	if _, err := conn.Write(hdr); err != nil {
		return err
	}
	_, err := conn.Write(payload)
	return err
}
