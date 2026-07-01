// Package event provides a minimal in-process pub/sub bus.
// It is intentionally synchronous so callers can await side effects in tests;
// swap for an MQ in production without changing ContactService.Publish callers.
package event

import (
	"sync"
)

// Event is a published message.
type Event struct {
	Topic   string
	Payload any
}

// Handler consumes an event.
type Handler func(Event)

// Bus is a topic-keyed, in-process event bus. Safe for concurrent use.
type Bus struct {
	mu   sync.RWMutex
	subs map[string][]Handler
}

// New creates an empty bus.
func New() *Bus {
	return &Bus{subs: make(map[string][]Handler)}
}

// Subscribe registers a handler for a topic.
func (b *Bus) Subscribe(topic string, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs[topic] = append(b.subs[topic], h)
}

// Publish synchronously dispatches e to all subscribers of e.Topic.
// A panicking handler is recovered so one bad subscriber doesn't break the caller.
func (b *Bus) Publish(e Event) {
	b.mu.RLock()
	handlers := append([]Handler(nil), b.subs[e.Topic]...)
	b.mu.RUnlock()
	for _, h := range handlers {
		func() {
			defer func() { _ = recover() }()
			h(e)
		}()
	}
}
