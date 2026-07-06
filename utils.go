package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

const maxCaptureBody = 256 * 1024

func parseUint16(s string) (uint16, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty number")
	}
	n, err := strconv.ParseUint(s, 0, 16)
	if err != nil {
		return 0, err
	}
	return uint16(n), nil
}

func parseValues(raw string) ([]uint16, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("empty values")
	}
	fields := strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\n' || r == '\t' })
	vals := make([]uint16, 0, len(fields))
	for _, f := range fields {
		if strings.TrimSpace(f) == "" {
			continue
		}
		v, err := parseUint16(f)
		if err != nil {
			return nil, err
		}
		vals = append(vals, v)
	}
	if len(vals) == 0 {
		return nil, fmt.Errorf("empty values")
	}
	return vals, nil
}

func valuesToStrings(values []uint16) []string {
	out := make([]string, 0, len(values))
	limit := len(values)
	if limit > 80 {
		limit = 80
	}
	for i := 0; i < limit; i++ {
		out = append(out, strconv.Itoa(int(values[i])))
	}
	if len(values) > limit {
		out = append(out, fmt.Sprintf("... +%d", len(values)-limit))
	}
	return out
}

func joinUint16(vals []uint16, sep string) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = strconv.Itoa(int(v))
	}
	return strings.Join(parts, sep)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func readLimitedBody(r io.Reader) []byte {
	b, _ := io.ReadAll(io.LimitReader(r, maxCaptureBody))
	return b
}

func spacedHex(b []byte) string {
	s := strings.ToUpper(hex.EncodeToString(b))
	if s == "" {
		return ""
	}
	var out strings.Builder
	for i := 0; i < len(s); i += 2 {
		if i > 0 {
			out.WriteByte(' ')
		}
		end := i + 2
		if end > len(s) {
			end = len(s)
		}
		out.WriteString(s[i:end])
	}
	return out.String()
}

func copyHTTPHeaders(dst, src http.Header) {
	skip := map[string]bool{"Connection": true, "Keep-Alive": true, "Proxy-Authenticate": true, "Proxy-Authorization": true, "Te": true, "Trailer": true, "Transfer-Encoding": true, "Upgrade": true, "Host": true}
	for k, vv := range src {
		if skip[http.CanonicalHeaderKey(k)] {
			continue
		}
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}
