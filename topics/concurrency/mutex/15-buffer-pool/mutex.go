//go:build !solution

package exercise

import "bytes"

// BufferPool hands out empty *bytes.Buffer values and reuses them, to save
// allocations. Every buffer that Get returns is empty.
type BufferPool struct{}

// NewBufferPool returns an empty pool.
func NewBufferPool() *BufferPool {
	// TODO: implement
	return &BufferPool{}
}

// Get returns an empty buffer, reusing one from the pool when possible.
func (p *BufferPool) Get() *bytes.Buffer {
	// TODO: implement
	return nil
}

// Put empties b and returns it to the pool.
func (p *BufferPool) Put(b *bytes.Buffer) {
	// TODO: implement
}
