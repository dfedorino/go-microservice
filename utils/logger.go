package utils

import (
	"context"
	"log"
	"sync"
	"time"
)

type AuditEvent struct {
	Action string    `json:"action"`
	UserID int       `json:"user_id,omitempty"`
	Method string    `json:"method"`
	Error  string    `json:"error,omitempty"`
	At     time.Time `json:"at"`
}

type AuditLog struct {
	events chan AuditEvent
	done   chan struct{}
	mu     sync.RWMutex
	closed bool
}

func NewAuditLog(logger *log.Logger) *AuditLog {
	audit := &AuditLog{
		events: make(chan AuditEvent, 128),
		done:   make(chan struct{}),
	}
	go func() {
		defer close(audit.done)
		for event := range audit.events {
			if event.Error != "" {
				logger.Printf("request error method=%s error=%q", event.Method, event.Error)
				continue
			}
			logger.Printf("audit action=%s user_id=%d", event.Action, event.UserID)
		}
	}()
	return audit
}

func (a *AuditLog) Record(ctx context.Context, event AuditEvent) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.closed {
		return
	}
	select {
	case a.events <- event:
	case <-ctx.Done():
	}
}

func (a *AuditLog) Close() {
	a.mu.Lock()
	a.closed = true
	close(a.events)
	a.mu.Unlock()
	<-a.done
}
