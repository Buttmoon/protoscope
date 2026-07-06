package main

import (
	"net"
	"strings"
)

func serveUDP(addr string, mem *RegisterMemory, store *EventStore) error {
	pc, err := net.ListenPacket("udp", addr)
	if err != nil {
		return err
	}
	defer pc.Close()
	buf := make([]byte, 64*1024)
	for {
		n, remote, err := pc.ReadFrom(buf)
		if err != nil {
			return err
		}
		payload := string(buf[:n])
		resp, event := handleUDPDatagram(payload, remote.String(), mem)
		event.Protocol = "udp"
		event.Mode = "datagram"
		event.Remote = remote.String()
		event.Body = payload
		event.RequestHex = spacedHex(buf[:n])
		if len(resp) > 0 {
			_, _ = pc.WriteTo(resp, remote)
			event.ResponseBody = string(resp)
			event.ResponseHex = spacedHex(resp)
		}
		store.Add(event)
	}
}

func handleUDPDatagram(payload, remote string, mem *RegisterMemory) ([]byte, CaptureEvent) {
	line := strings.TrimSpace(payload)
	if line == "" {
		return []byte("OK\n"), CaptureEvent{Status: "ok", Note: "empty udp packet"}
	}
	resp, e := handleTCPLine(line, remote, mem)
	e.Protocol = "udp"
	e.Mode = "datagram"
	return resp, e
}
