package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type RegisterCell struct {
	Value     uint16 `json:"value"`
	UpdatedAt string `json:"updated_at"`
	UpdatedBy string `json:"updated_by"`
}

type RegisterMemory struct {
	mu        sync.RWMutex
	stateFile string
	holding   map[uint16]RegisterCell
	input     map[uint16]RegisterCell
	coil      map[uint16]RegisterCell
	discrete  map[uint16]RegisterCell
}

func NewRegisterMemory() *RegisterMemory {
	return &RegisterMemory{holding: make(map[uint16]RegisterCell), input: make(map[uint16]RegisterCell), coil: make(map[uint16]RegisterCell), discrete: make(map[uint16]RegisterCell)}
}

func (m *RegisterMemory) UseStateFile(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stateFile = path
	return m.loadLocked(path)
}

func (m *RegisterMemory) loadLocked(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	var snap map[string]map[string]RegisterCell
	if err := json.Unmarshal(b, &snap); err != nil {
		return fmt.Errorf("load state file: %w", err)
	}
	m.holding = restoreBank(snap["holding"])
	m.input = restoreBank(snap["input"])
	m.coil = restoreBank(snap["coil"])
	m.discrete = restoreBank(snap["discrete"])
	return nil
}

func restoreBank(in map[string]RegisterCell) map[uint16]RegisterCell {
	out := make(map[uint16]RegisterCell, len(in))
	for k, v := range in {
		n, err := strconv.ParseUint(k, 10, 16)
		if err == nil {
			out[uint16(n)] = v
		}
	}
	return out
}

func (m *RegisterMemory) saveLocked() error {
	if m.stateFile == "" {
		return nil
	}
	if err := os.MkdirAll(filepathDir(m.stateFile), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(m.snapshotLocked(), "", "  ")
	if err != nil {
		return err
	}
	tmp := m.stateFile + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, m.stateFile)
}

func filepathDir(path string) string {
	idx := strings.LastIndexAny(path, `/\\`)
	if idx <= 0 {
		return "."
	}
	return path[:idx]
}

func normalizeRegisterType(kind string) (string, error) {
	k := strings.ToLower(strings.TrimSpace(kind))
	switch k {
	case "", "holding", "holdings", "hr", "register", "registers":
		return "holding", nil
	case "input", "inputs", "ir", "input_register", "input_registers":
		return "input", nil
	case "coil", "coils", "co":
		return "coil", nil
	case "discrete", "discretes", "di", "discrete_input", "discrete_inputs":
		return "discrete", nil
	default:
		return "", fmt.Errorf("unknown register type: %s", kind)
	}
}

func (m *RegisterMemory) bank(kind string) (string, map[uint16]RegisterCell, error) {
	k, err := normalizeRegisterType(kind)
	if err != nil {
		return "", nil, err
	}
	switch k {
	case "holding":
		return k, m.holding, nil
	case "input":
		return k, m.input, nil
	case "coil":
		return k, m.coil, nil
	case "discrete":
		return k, m.discrete, nil
	default:
		return "", nil, fmt.Errorf("unknown register type: %s", kind)
	}
}

func (m *RegisterMemory) SetMany(kind string, addr uint16, values []uint16, source string) (string, error) {
	if len(values) == 0 {
		return "", fmt.Errorf("empty values")
	}
	if len(values) > (1<<16)-int(addr) {
		return "", fmt.Errorf("register range exceeds address space")
	}
	if source == "" {
		source = "unknown"
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	k, bank, err := m.bank(kind)
	if err != nil {
		return "", err
	}
	now := time.Now().Format(time.RFC3339Nano)
	for i, v := range values {
		if k == "coil" || k == "discrete" {
			if v != 0 {
				v = 1
			}
		}
		bank[addr+uint16(i)] = RegisterCell{Value: v, UpdatedAt: now, UpdatedBy: source}
	}
	if err := m.saveLocked(); err != nil {
		return k, err
	}
	return k, nil
}

func (m *RegisterMemory) GetMany(kind string, addr uint16, qty uint16) (string, []uint16, error) {
	if qty == 0 {
		qty = 1
	}
	if int(qty) > (1<<16)-int(addr) {
		return "", nil, fmt.Errorf("register range exceeds address space")
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	k, bank, err := m.bank(kind)
	if err != nil {
		return "", nil, err
	}
	values := make([]uint16, qty)
	for i := uint16(0); i < qty; i++ {
		values[i] = bank[addr+i].Value
	}
	return k, values, nil
}

func (m *RegisterMemory) Snapshot() map[string]map[string]RegisterCell {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.snapshotLocked()
}

func (m *RegisterMemory) snapshotLocked() map[string]map[string]RegisterCell {
	return map[string]map[string]RegisterCell{"holding": copyBank(m.holding), "input": copyBank(m.input), "coil": copyBank(m.coil), "discrete": copyBank(m.discrete)}
}

func copyBank(in map[uint16]RegisterCell) map[string]RegisterCell {
	out := make(map[string]RegisterCell, len(in))
	keys := make([]int, 0, len(in))
	for k := range in {
		keys = append(keys, int(k))
	}
	sort.Ints(keys)
	for _, k := range keys {
		out[strconv.Itoa(k)] = in[uint16(k)]
	}
	return out
}
