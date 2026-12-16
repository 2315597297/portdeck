package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func (s *Server) scheduleBroadcast() {
	s.bcastMu.Lock()
	defer s.bcastMu.Unlock()
	if s.bcastTimer != nil {
		return
	}
	s.bcastTimer = time.AfterFunc(250*time.Millisecond, func() {
		s.bcastMu.Lock()
		s.bcastTimer = nil
		s.bcastMu.Unlock()
		s.broadcastNow()
	})
}

func (s *Server) broadcastNow() {
	s.sseMu.RLock()
	if len(s.sseSubs) == 0 {
		s.sseMu.RUnlock()
		return
	}
	s.sseMu.RUnlock()

	raw, err := json.Marshal(s.GetSnapshot())
	if err != nil {
		return
	}

	s.sseMu.RLock()
	for ch := range s.sseSubs {
		select {
		case ch <- raw:
		default:
		}
	}
	s.sseMu.RUnlock()
}

func (s *Server) serveSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan []byte, 8)
	s.sseMu.Lock()
	s.sseSubs[ch] = struct{}{}
	s.sseMu.Unlock()
	defer func() {
		s.sseMu.Lock()
		delete(s.sseSubs, ch)
		s.sseMu.Unlock()
	}()

	// Send initial snapshot immediately.
	if raw, err := json.Marshal(s.GetSnapshot()); err == nil {
		_, _ = fmt.Fprintf(w, "event: snapshot\ndata: %s\n\n", raw)
		flusher.Flush()
	}

	keepAlive := time.NewTicker(20 * time.Second)
	defer keepAlive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case data := <-ch:
			_, _ = fmt.Fprintf(w, "event: snapshot\ndata: %s\n\n", data)
			flusher.Flush()
		case <-keepAlive.C:
			_, _ = fmt.Fprint(w, ": keepalive\n\n")
			flusher.Flush()
		}
	}
}
