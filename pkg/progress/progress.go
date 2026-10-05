// Package progress keeps the latest reading of a long job the window polls:
// a render, a game import, an image download, or the WebP conversion.
//
// The job writes its reading into a [Tracker]; a binding reads it when the
// window polls. [Percent] turns done and total into the value of a bar.
package progress

import "sync"

// Tracker holds one reading of a job, safe for many goroutines.
// The zero value holds the zero reading. A Tracker must not be copied.
type Tracker[T any] struct {
	mu    sync.Mutex
	state T
}

// New returns a tracker that starts with the reading initial.
func New[T any](initial T) *Tracker[T] {
	return &Tracker[T]{state: initial}
}

// Get returns the current reading.
func (t *Tracker[T]) Get() T {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.state
}

// Set replaces the reading.
func (t *Tracker[T]) Set(state T) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.state = state
}

// Update changes the reading in place, under the lock.
// change must not call the tracker again.
func (t *Tracker[T]) Update(change func(*T)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	change(&t.state)
}

// Percent is done of total as 0–100, the value of a bar.
// A total of 0 or less reads as 0; done past total reads as 100.
func Percent[N int | int64 | uint64](done, total N) float32 {
	if total <= 0 {
		return 0
	}
	return min(float32(done)/float32(total)*100, 100)
}
