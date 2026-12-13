package main

import (
	"path/filepath"
	"reflect"
	"sync"
	"testing"
)

func TestRegisterRangeDoesNotWrap(t *testing.T) {
	memory := NewRegisterMemory()
	if _, err := memory.SetMany("holding", 0, []uint16{17}, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := memory.SetMany("holding", 65535, []uint16{42}, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := memory.SetMany("holding", 65535, []uint16{1, 2}, "test"); err == nil {
		t.Fatal("expected overflowing write to fail")
	}
	if _, _, err := memory.GetMany("holding", 65535, 2); err == nil {
		t.Fatal("expected overflowing read to fail")
	}
	for addr, want := range map[uint16]uint16{0: 17, 65535: 42} {
		_, got, err := memory.GetMany("holding", addr, 1)
		if err != nil || !reflect.DeepEqual(got, []uint16{want}) {
			t.Errorf("read at %d = %v, %v; want %d", addr, got, err, want)
		}
	}
}

func TestRegisterStatePersistsNormalizedCoils(t *testing.T) {
	state := filepath.Join(t.TempDir(), "registers.json")
	memory := NewRegisterMemory()
	if err := memory.UseStateFile(state); err != nil {
		t.Fatal(err)
	}
	if _, err := memory.SetMany("coils", 20, []uint16{2, 0}, "test"); err != nil {
		t.Fatal(err)
	}
	reopened := NewRegisterMemory()
	if err := reopened.UseStateFile(state); err != nil {
		t.Fatal(err)
	}
	kind, got, err := reopened.GetMany("coil", 20, 2)
	if err != nil || kind != "coil" || !reflect.DeepEqual(got, []uint16{1, 0}) {
		t.Fatalf("reopened read = %q, %v, %v", kind, got, err)
	}
}

func TestConcurrentRegisterReadersAndWriters(t *testing.T) {
	memory := NewRegisterMemory()
	var workers sync.WaitGroup
	for addr := uint16(1); addr <= 16; addr++ {
		workers.Add(1)
		go func(addr uint16) {
			defer workers.Done()
			if _, err := memory.SetMany("holding", addr, []uint16{addr}, "test"); err != nil {
				t.Error(err)
				return
			}
			_, got, err := memory.GetMany("holding", addr, 1)
			if err != nil || !reflect.DeepEqual(got, []uint16{addr}) {
				t.Errorf("read at %d = %v, %v", addr, got, err)
			}
		}(addr)
	}
	workers.Wait()
}
