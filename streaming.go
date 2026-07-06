package main

import (
	"fmt"
	"net/http"
	"time"
)

func sseHandler(store *EventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		ch := store.Subscribe()
		defer store.Unsubscribe(ch)
		_, _ = fmt.Fprintf(w, ": connected\n\n")
		flusher.Flush()
		for {
			select {
			case <-r.Context().Done():
				return
			case b := <-ch:
				_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
				flusher.Flush()
			case <-time.After(20 * time.Second):
				_, _ = fmt.Fprintf(w, ": ping\n\n")
				flusher.Flush()
			}
		}
	}
}
