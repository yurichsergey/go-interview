//go:build solution

package exercise

import "sync"

// Broker sends each published message to every subscriber. Create one with NewBroker.
// The zero value is not usable.
type Broker struct {
	mu     sync.Mutex
	subs   []chan string
	closed bool
}

// NewBroker returns a broker with no subscribers.
func NewBroker() *Broker {
	return &Broker{}
}

// Subscribe returns a channel that receives every message published after this call.
// Each subscriber gets a buffer of 10 messages.
func (b *Broker) Subscribe() <-chan string {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan string, 10)
	if b.closed {
		close(ch)
		return ch
	}
	b.subs = append(b.subs, ch)
	return ch
}

// Publish sends msg to every subscriber, in the order the messages were published. It
// does nothing after Close.
func (b *Broker) Publish(msg string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	for _, ch := range b.subs {
		ch <- msg
	}
}

// Close closes every subscriber channel. Later calls to Publish do nothing, and Close
// may be called only once.
func (b *Broker) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
	for _, ch := range b.subs {
		close(ch)
	}
}
