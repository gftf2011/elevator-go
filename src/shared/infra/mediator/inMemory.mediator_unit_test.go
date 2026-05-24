package mediator

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"paste-bin-go/src/shared/domain/events"
)

type stubEvent struct{ name string }

func (e stubEvent) GetEventName() string { return e.name }

type countingHandler struct {
	count atomic.Int32
	wg    *sync.WaitGroup
}

func (h *countingHandler) Handle(_ events.Event) error {
	defer h.wg.Done()
	h.count.Add(1)
	return nil
}

func TestInMemoryMediator_WhenHandlerSubscribed_ThenPublishCallsItInBackground(t *testing.T) {
	m := NewInMemoryMediator()
	var wg sync.WaitGroup
	wg.Add(1)
	h := &countingHandler{wg: &wg}

	m.Subscribe("user.created", h)
	m.Publish(stubEvent{"user.created"})

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("handler was not called within timeout")
	}

	if h.count.Load() != 1 {
		t.Errorf("expected handler called 1 time, got %d", h.count.Load())
	}
}

func TestInMemoryMediator_WhenMultipleHandlersSubscribed_ThenAllAreCalledInBackground(t *testing.T) {
	m := NewInMemoryMediator()
	var wg sync.WaitGroup
	wg.Add(3)
	handlers := []*countingHandler{
		{wg: &wg},
		{wg: &wg},
		{wg: &wg},
	}

	for _, h := range handlers {
		m.Subscribe("order.placed", h)
	}
	m.Publish(stubEvent{"order.placed"})

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("not all handlers were called within timeout")
	}

	for i, h := range handlers {
		if h.count.Load() != 1 {
			t.Errorf("handler[%d]: expected 1 call, got %d", i, h.count.Load())
		}
	}
}

func TestInMemoryMediator_WhenEventHasNoSubscribers_ThenPublishIsNoOp(t *testing.T) {
	m := NewInMemoryMediator()
	m.Publish(stubEvent{"unknown.event"})
}

func TestInMemoryMediator_WhenHandlerSubscribedToDifferentEvent_ThenItIsNotCalled(t *testing.T) {
	m := NewInMemoryMediator()
	var wg sync.WaitGroup
	wg.Add(1)
	called := &countingHandler{wg: &wg}
	notCalled := &countingHandler{wg: &sync.WaitGroup{}}

	m.Subscribe("a", called)
	m.Subscribe("b", notCalled)
	m.Publish(stubEvent{"a"})

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("handler for event 'a' was not called within timeout")
	}

	time.Sleep(50 * time.Millisecond)
	if notCalled.count.Load() != 0 {
		t.Errorf("handler for event 'b' should not have been called, got %d calls", notCalled.count.Load())
	}
}
