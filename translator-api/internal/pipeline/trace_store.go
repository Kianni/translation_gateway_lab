package pipeline

import (
	"sync"
	"time"

	"translation-gateway/translator-api/internal/models"
)

// TraceStore stores traces with TTL
type TraceStore struct {
	mu      sync.RWMutex
	traces  map[string]*models.Trace
	ttl     time.Duration
	cleanup *time.Ticker
}

// NewTraceStore creates a new trace store
func NewTraceStore(ttl time.Duration) *TraceStore {
	store := &TraceStore{
		traces: make(map[string]*models.Trace),
		ttl:    ttl,
	}

	// Start cleanup goroutine
	store.cleanup = time.NewTicker(5 * time.Minute)
	go store.cleanupLoop()

	return store
}

// Store stores a trace
func (s *TraceStore) Store(trace *models.Trace) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.traces[trace.ID] = trace
}

// Get retrieves a trace by ID
func (s *TraceStore) Get(id string) (*models.Trace, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	trace, ok := s.traces[id]
	if !ok {
		return nil, false
	}
	// Check if expired
	if time.Since(trace.Timestamp) > s.ttl {
		return nil, false
	}
	return trace, true
}

func (s *TraceStore) cleanupLoop() {
	for range s.cleanup.C {
		s.mu.Lock()
		now := time.Now()
		for id, trace := range s.traces {
			if now.Sub(trace.Timestamp) > s.ttl {
				delete(s.traces, id)
			}
		}
		s.mu.Unlock()
	}
}

