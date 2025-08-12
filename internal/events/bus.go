package events

import "sync"

type Event interface{ Type() string }

type Listener func(Event)

type Bus struct {
	mu   sync.RWMutex
	subs map[string][]Listener
}

func NewBus() *Bus { return &Bus{subs: make(map[string][]Listener)} }

func (b *Bus) Publish(e Event) {
	b.mu.RLock()
	ls := append([]Listener{}, b.subs[e.Type()]...)
	b.mu.RUnlock()
	for _, l := range ls {
		l(e)
	}
}

func (b *Bus) Subscribe(eventType string, l Listener) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs[eventType] = append(b.subs[eventType], l)
}
