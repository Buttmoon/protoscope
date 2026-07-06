package main

import (
	"encoding/json"
	"sync"
	"sync/atomic"
	"time"
)

type CaptureEvent struct {
	ID            int64    `json:"id"`
	Timestamp     string   `json:"timestamp"`
	Protocol      string   `json:"protocol"`
	Mode          string   `json:"mode"`
	Direction     string   `json:"direction,omitempty"`
	Remote        string   `json:"remote,omitempty"`
	Target        string   `json:"target,omitempty"`
	DurationMs    int64    `json:"duration_ms,omitempty"`
	StatusCode    int      `json:"status_code,omitempty"`
	TransactionID uint16   `json:"transaction_id,omitempty"`
	UnitID        uint8    `json:"unit_id,omitempty"`
	FunctionCode  uint8    `json:"function_code,omitempty"`
	Function      string   `json:"function,omitempty"`
	RegisterType  string   `json:"register_type,omitempty"`
	Address       int      `json:"address,omitempty"`
	Quantity      int      `json:"quantity,omitempty"`
	Values        []string `json:"values,omitempty"`
	Status        string   `json:"status"`
	Error         string   `json:"error,omitempty"`
	Method        string   `json:"method,omitempty"`
	Path          string   `json:"path,omitempty"`
	Headers       string   `json:"headers,omitempty"`
	Body          string   `json:"body,omitempty"`
	ResponseBody  string   `json:"response_body,omitempty"`
	RequestHex    string   `json:"request_hex,omitempty"`
	ResponseHex   string   `json:"response_hex,omitempty"`
	Note          string   `json:"note,omitempty"`
}

type EventStore struct {
	mu          sync.Mutex
	events      []CaptureEvent
	nextID      int64
	limit       int
	subscribers map[chan []byte]struct{}
}

func NewEventStore(limit int) *EventStore {
	if limit <= 0 {
		limit = 1000
	}
	return &EventStore{limit: limit, subscribers: make(map[chan []byte]struct{})}
}

func (s *EventStore) Add(e CaptureEvent) {
	e.ID = atomic.AddInt64(&s.nextID, 1)
	e.Timestamp = time.Now().Format(time.RFC3339Nano)
	if e.Status == "" {
		e.Status = "ok"
	}
	b, _ := json.Marshal(e)

	s.mu.Lock()
	s.events = append(s.events, e)
	if len(s.events) > s.limit {
		s.events = s.events[len(s.events)-s.limit:]
	}
	for ch := range s.subscribers {
		select {
		case ch <- b:
		default:
		}
	}
	s.mu.Unlock()
}

func (s *EventStore) List() []CaptureEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]CaptureEvent, len(s.events))
	copy(out, s.events)
	return out
}

func (s *EventStore) Clear() {
	s.mu.Lock()
	s.events = nil
	s.mu.Unlock()
}

func (s *EventStore) Subscribe() chan []byte {
	ch := make(chan []byte, 100)
	s.mu.Lock()
	s.subscribers[ch] = struct{}{}
	s.mu.Unlock()
	return ch
}

func (s *EventStore) Unsubscribe(ch chan []byte) {
	s.mu.Lock()
	delete(s.subscribers, ch)
	close(ch)
	s.mu.Unlock()
}

func (s *EventStore) Stats() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	byProtocol := map[string]int{}
	byStatus := map[string]int{}
	byDirection := map[string]int{}
	for _, e := range s.events {
		byProtocol[e.Protocol]++
		byStatus[e.Status]++
		byDirection[e.Direction]++
	}
	return map[string]any{"total": len(s.events), "by_protocol": byProtocol, "by_status": byStatus, "by_direction": byDirection, "limit": s.limit}
}
