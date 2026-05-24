package mediator

import (
	"sync"

	"paste-bin-go/src/shared/domain/events"
)

type InMemoryMediator struct {
	mu       sync.RWMutex
	handlers map[string][]events.EventHandler
}

func NewInMemoryMediator() *InMemoryMediator {
	return &InMemoryMediator{
		handlers: make(map[string][]events.EventHandler),
	}
}

func (m *InMemoryMediator) Subscribe(eventName string, handler events.EventHandler) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.handlers[eventName] = append(m.handlers[eventName], handler)
}

func (m *InMemoryMediator) Publish(event events.Event) {
	m.mu.RLock()
	handlers := make([]events.EventHandler, len(m.handlers[event.GetEventName()]))
	copy(handlers, m.handlers[event.GetEventName()])
	m.mu.RUnlock()

	for _, handler := range handlers {
		go handler.Handle(event)
	}
}
