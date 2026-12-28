//go:build solution

package exercise

import (
	"bytes"
	"sync"
)

// BufferPool hands out empty *bytes.Buffer values and reuses them, to save
// allocations. Every buffer that Get returns is empty.
type BufferPool struct {
	pool sync.Pool
}

// NewBufferPool returns an empty pool.
func NewBufferPool() *BufferPool {
	return &BufferPool{
		pool: sync.Pool{
			New: func() any { return new(bytes.Buffer) },
		},
	}
}

// Get returns an empty buffer, reusing one from the pool when possible.
func (p *BufferPool) Get() *bytes.Buffer {
	return p.pool.Get().(*bytes.Buffer)
}

// Put empties b and returns it to the pool.
func (p *BufferPool) Put(b *bytes.Buffer) {
	b.Reset()
	p.pool.Put(b)
}
