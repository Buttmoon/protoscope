package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

func serveModbus(ctx context.Context, addr, upstream string, mem *RegisterMemory, store *EventStore) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer ln.Close()
	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return nil
			default:
				return err
			}
		}
		go handleModbusConn(conn, upstream, mem, store)
	}
}

func handleModbusConn(conn net.Conn, upstream string, mem *RegisterMemory, store *EventStore) {
	defer conn.Close()
	remote := conn.RemoteAddr().String()
	reader := bufio.NewReader(conn)
	for {
		req, err := readModbusFrame(reader)
		if err != nil {
			if !errors.Is(err, io.EOF) && !strings.Contains(err.Error(), "connection reset") {
				store.Add(CaptureEvent{Protocol: "modbus", Mode: "server", Remote: remote, Status: "error", Error: err.Error()})
			}
			return
		}
		var resp []byte
		var event CaptureEvent
		if upstream != "" {
			resp, event = proxyModbus(req, upstream, remote)
		} else {
			resp, event = handleModbusMock(req, remote, mem)
		}
		if len(resp) > 0 {
			if _, err := conn.Write(resp); err != nil {
				event.Status = "error"
				event.Error = "write response: " + err.Error()
			}
		}
		store.Add(event)
	}
}

func readModbusFrame(r *bufio.Reader) ([]byte, error) {
	hdr := make([]byte, 7)
	if _, err := io.ReadFull(r, hdr); err != nil {
		return nil, err
	}
	if binary.BigEndian.Uint16(hdr[2:4]) != 0 {
		return hdr, fmt.Errorf("not Modbus TCP: protocol id=%d", binary.BigEndian.Uint16(hdr[2:4]))
	}
	length := int(binary.BigEndian.Uint16(hdr[4:6]))
	if length < 2 || length > 260 {
		return hdr, fmt.Errorf("invalid MBAP length=%d", length)
	}
	pdu := make([]byte, length-1)
	if _, err := io.ReadFull(r, pdu); err != nil {
		return hdr, err
	}
	return append(hdr, pdu...), nil
}

func proxyModbus(req []byte, upstream, remote string) ([]byte, CaptureEvent) {
	e := decodeModbusEvent(req, nil, remote)
	e.Mode = "proxy"
	e.Direction = "in/out"
	e.Target = upstream
	d := net.Dialer{Timeout: 5 * time.Second}
	started := time.Now()
	c, err := d.Dial("tcp", upstream)
	if err != nil {
		e.Status = "error"
		e.Error = "upstream dial: " + err.Error()
		return nil, e
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	if _, err := c.Write(req); err != nil {
		e.Status = "error"
		e.Error = "upstream write: " + err.Error()
		return nil, e
	}
	br := bufio.NewReader(c)
	resp, err := readModbusFrame(br)
	if err != nil {
		e.Status = "error"
		e.Error = "upstream read: " + err.Error()
		return nil, e
	}
	e = decodeModbusEvent(req, resp, remote)
	e.Mode = "proxy"
	e.Direction = "in/out"
	e.Target = upstream
	e.DurationMs = time.Since(started).Milliseconds()
	return resp, e
}

func handleModbusMock(req []byte, remote string, mem *RegisterMemory) ([]byte, CaptureEvent) {
	e := decodeModbusEvent(req, nil, remote)
	e.Mode = "server"
	e.Direction = "incoming"
	if len(req) < 8 {
		e.Status = "error"
		e.Error = "short frame"
		return nil, e
	}
	unit := req[6]
	pdu := req[7:]
	fc := pdu[0]
	var respPDU []byte
	var err error
	source := fmt.Sprintf("modbus:%s", remote)
	switch fc {
	case 1, 2:
		respPDU, err = mockReadBits(fc, pdu, mem)
	case 3, 4:
		respPDU, err = mockReadRegisters(fc, pdu, mem)
	case 5:
		respPDU, err = mockWriteSingleCoil(pdu, mem, source)
	case 6:
		respPDU, err = mockWriteSingleRegister(pdu, mem, source)
	case 15:
		respPDU, err = mockWriteMultipleCoils(pdu, mem, source)
	case 16:
		respPDU, err = mockWriteMultipleRegisters(pdu, mem, source)
	default:
		respPDU = []byte{fc | 0x80, 0x01}
		err = fmt.Errorf("unsupported function code %d", fc)
	}
	if err != nil {
		e.Status = "error"
		e.Error = err.Error()
		if len(respPDU) == 0 {
			respPDU = []byte{fc | 0x80, 0x03}
		}
	}
	resp := buildModbusFrame(req[0:6], unit, respPDU)
	decoded := decodeModbusEvent(req, resp, remote)
	decoded.Mode = e.Mode
	decoded.Direction = e.Direction
	decoded.Status = e.Status
	decoded.Error = e.Error
	return resp, decoded
}

func mockReadRegisters(fc uint8, pdu []byte, mem *RegisterMemory) ([]byte, error) {
	if len(pdu) != 5 {
		return []byte{fc | 0x80, 0x03}, fmt.Errorf("bad read register request length=%d", len(pdu))
	}
	addr := binary.BigEndian.Uint16(pdu[1:3])
	qty := binary.BigEndian.Uint16(pdu[3:5])
	if qty < 1 || qty > 125 {
		return []byte{fc | 0x80, 0x03}, fmt.Errorf("bad quantity=%d", qty)
	}
	kind := "holding"
	if fc == 4 {
		kind = "input"
	}
	_, values, err := mem.GetMany(kind, addr, qty)
	if err != nil {
		return []byte{fc | 0x80, 0x03}, err
	}
	resp := make([]byte, 2+int(qty)*2)
	resp[0] = fc
	resp[1] = byte(qty * 2)
	for i, val := range values {
		binary.BigEndian.PutUint16(resp[2+i*2:], val)
	}
	return resp, nil
}

func mockReadBits(fc uint8, pdu []byte, mem *RegisterMemory) ([]byte, error) {
	if len(pdu) != 5 {
		return []byte{fc | 0x80, 0x03}, fmt.Errorf("bad read bits request length=%d", len(pdu))
	}
	addr := binary.BigEndian.Uint16(pdu[1:3])
	qty := binary.BigEndian.Uint16(pdu[3:5])
	if qty < 1 || qty > 2000 {
		return []byte{fc | 0x80, 0x03}, fmt.Errorf("bad quantity=%d", qty)
	}
	kind := "coil"
	if fc == 2 {
		kind = "discrete"
	}
	_, values, err := mem.GetMany(kind, addr, qty)
	if err != nil {
		return []byte{fc | 0x80, 0x03}, err
	}
	byteCount := int((qty + 7) / 8)
	resp := make([]byte, 2+byteCount)
	resp[0] = fc
	resp[1] = byte(byteCount)
	for i, val := range values {
		if val != 0 {
			resp[2+i/8] |= 1 << (uint(i) % 8)
		}
	}
	return resp, nil
}

func mockWriteSingleCoil(pdu []byte, mem *RegisterMemory, source string) ([]byte, error) {
	if len(pdu) != 5 {
		return nil, fmt.Errorf("bad write single coil length=%d", len(pdu))
	}
	addr := binary.BigEndian.Uint16(pdu[1:3])
	val := binary.BigEndian.Uint16(pdu[3:5])
	switch val {
	case 0xFF00:
		_, _ = mem.SetMany("coil", addr, []uint16{1}, source)
	case 0x0000:
		_, _ = mem.SetMany("coil", addr, []uint16{0}, source)
	default:
		return []byte{pdu[0] | 0x80, 0x03}, fmt.Errorf("bad coil value=0x%04x", val)
	}
	return append([]byte(nil), pdu...), nil
}

func mockWriteSingleRegister(pdu []byte, mem *RegisterMemory, source string) ([]byte, error) {
	if len(pdu) != 5 {
		return nil, fmt.Errorf("bad write single register length=%d", len(pdu))
	}
	addr := binary.BigEndian.Uint16(pdu[1:3])
	val := binary.BigEndian.Uint16(pdu[3:5])
	_, _ = mem.SetMany("holding", addr, []uint16{val}, source)
	return append([]byte(nil), pdu...), nil
}

func mockWriteMultipleCoils(pdu []byte, mem *RegisterMemory, source string) ([]byte, error) {
	if len(pdu) < 6 {
		return nil, fmt.Errorf("bad write multiple coils length=%d", len(pdu))
	}
	addr := binary.BigEndian.Uint16(pdu[1:3])
	qty := binary.BigEndian.Uint16(pdu[3:5])
	byteCount := int(pdu[5])
	if qty < 1 || qty > 1968 || len(pdu) != 6+byteCount {
		return []byte{pdu[0] | 0x80, 0x03}, fmt.Errorf("bad coils quantity/byteCount qty=%d byteCount=%d", qty, byteCount)
	}
	values := make([]uint16, qty)
	for i := uint16(0); i < qty; i++ {
		if (pdu[6+int(i/8)] & (1 << (i % 8))) != 0 {
			values[i] = 1
		}
	}
	_, _ = mem.SetMany("coil", addr, values, source)
	resp := make([]byte, 5)
	resp[0] = pdu[0]
	copy(resp[1:5], pdu[1:5])
	return resp, nil
}

func mockWriteMultipleRegisters(pdu []byte, mem *RegisterMemory, source string) ([]byte, error) {
	if len(pdu) < 6 {
		return nil, fmt.Errorf("bad write multiple registers length=%d", len(pdu))
	}
	addr := binary.BigEndian.Uint16(pdu[1:3])
	qty := binary.BigEndian.Uint16(pdu[3:5])
	byteCount := int(pdu[5])
	if qty < 1 || qty > 123 || byteCount != int(qty)*2 || len(pdu) != 6+byteCount {
		return []byte{pdu[0] | 0x80, 0x03}, fmt.Errorf("bad register quantity/byteCount qty=%d byteCount=%d", qty, byteCount)
	}
	values := make([]uint16, qty)
	for i := uint16(0); i < qty; i++ {
		values[i] = binary.BigEndian.Uint16(pdu[6+int(i)*2:])
	}
	_, _ = mem.SetMany("holding", addr, values, source)
	resp := make([]byte, 5)
	resp[0] = pdu[0]
	copy(resp[1:5], pdu[1:5])
	return resp, nil
}

func buildModbusFrame(reqHeader []byte, unit uint8, pdu []byte) []byte {
	resp := make([]byte, 7+len(pdu))
	copy(resp[0:4], reqHeader[0:4])
	binary.BigEndian.PutUint16(resp[4:6], uint16(1+len(pdu)))
	resp[6] = unit
	copy(resp[7:], pdu)
	return resp
}

func decodeModbusEvent(req []byte, resp []byte, remote string) CaptureEvent {
	e := CaptureEvent{Protocol: "modbus", Remote: remote, RequestHex: spacedHex(req), ResponseHex: spacedHex(resp), Status: "ok"}
	if len(req) < 8 {
		e.Status = "error"
		e.Error = "short frame"
		return e
	}
	e.TransactionID = binary.BigEndian.Uint16(req[0:2])
	e.UnitID = req[6]
	pdu := req[7:]
	e.FunctionCode = pdu[0]
	e.Function = modbusFunctionName(pdu[0])
	if len(pdu) >= 5 {
		e.Address = int(binary.BigEndian.Uint16(pdu[1:3]))
		e.Quantity = int(binary.BigEndian.Uint16(pdu[3:5]))
	}
	switch pdu[0] {
	case 1:
		e.RegisterType = "coil"
		e.Direction = "read"
	case 2:
		e.RegisterType = "discrete"
		e.Direction = "read"
	case 3:
		e.RegisterType = "holding"
		e.Direction = "read"
	case 4:
		e.RegisterType = "input"
		e.Direction = "read"
	case 5:
		e.RegisterType = "coil"
		e.Direction = "write"
		if len(pdu) >= 5 {
			val := binary.BigEndian.Uint16(pdu[3:5])
			e.Values = []string{fmt.Sprintf("coil=%v", val == 0xFF00)}
			e.Quantity = 1
		}
	case 6:
		e.RegisterType = "holding"
		e.Direction = "write"
		if len(pdu) >= 5 {
			val := binary.BigEndian.Uint16(pdu[3:5])
			e.Values = []string{strconv.Itoa(int(val))}
			e.Quantity = 1
		}
	case 15:
		e.RegisterType = "coil"
		e.Direction = "write"
		if len(pdu) >= 6 {
			qty := binary.BigEndian.Uint16(pdu[3:5])
			e.Quantity = int(qty)
			e.Values = decodeCoilValues(pdu[6:], int(qty), 80)
		}
	case 16:
		e.RegisterType = "holding"
		e.Direction = "write"
		if len(pdu) >= 6 {
			qty := int(binary.BigEndian.Uint16(pdu[3:5]))
			e.Quantity = qty
			vals := make([]string, 0, qty)
			for i := 0; i < qty && i < 80 && 6+i*2+1 < len(pdu); i++ {
				vals = append(vals, strconv.Itoa(int(binary.BigEndian.Uint16(pdu[6+i*2:]))))
			}
			if qty > 80 {
				vals = append(vals, fmt.Sprintf("... +%d", qty-80))
			}
			e.Values = vals
		}
	}
	if len(resp) >= 9 && len(pdu) > 0 && (pdu[0] == 1 || pdu[0] == 2 || pdu[0] == 3 || pdu[0] == 4) {
		respPDU := resp[7:]
		if len(respPDU) >= 2 && respPDU[0] == pdu[0] && respPDU[0]&0x80 == 0 {
			qty := e.Quantity
			if pdu[0] == 1 || pdu[0] == 2 {
				e.Values = decodeCoilValues(respPDU[2:], qty, 80)
			} else {
				vals := make([]string, 0, qty)
				for i := 0; i < qty && i < 80 && 2+i*2+1 < len(respPDU); i++ {
					vals = append(vals, strconv.Itoa(int(binary.BigEndian.Uint16(respPDU[2+i*2:]))))
				}
				if qty > 80 {
					vals = append(vals, fmt.Sprintf("... +%d", qty-80))
				}
				e.Values = vals
			}
		}
	}
	return e
}

func decodeCoilValues(data []byte, qty, max int) []string {
	if qty > max {
		qty = max
	}
	out := make([]string, 0, qty)
	for i := 0; i < qty; i++ {
		v := false
		if i/8 < len(data) {
			v = (data[i/8] & (1 << (i % 8))) != 0
		}
		out = append(out, strconv.FormatBool(v))
	}
	return out
}

func modbusFunctionName(fc uint8) string {
	switch fc {
	case 1:
		return "Read Coils"
	case 2:
		return "Read Discrete Inputs"
	case 3:
		return "Read Holding Registers"
	case 4:
		return "Read Input Registers"
	case 5:
		return "Write Single Coil"
	case 6:
		return "Write Single Register"
	case 15:
		return "Write Multiple Coils"
	case 16:
		return "Write Multiple Registers"
	default:
		return fmt.Sprintf("Function %d", fc)
	}
}
