// Package main explores sync.WaitGroup, Mutex, RWMutex, and Once.
package main

import (
	"fmt"
	"sync"
)

// UnsafeCounter has a data race: many goroutines write value without any
// coordination. Running tests with -race is how you find this.
type UnsafeCounter struct {
	value int
}

func (c *UnsafeCounter) Inc() {
	c.value++
}

func (c *UnsafeCounter) Value() int {
	return c.value
}

// Counter protects its value with a mutex. Every read and write goes through
// Lock/Unlock, so concurrent increments are serialized.
type Counter struct {
	mu    sync.Mutex
	value int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.value++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.value
}

// Registry uses RWMutex: many readers may hold RLock at once, but a writer
// using Lock gets exclusive access.
type Registry struct {
	mu    sync.RWMutex
	items map[string]int
}

func NewRegistry() *Registry {
	return &Registry{items: make(map[string]int)}
}

func (r *Registry) Set(key string, value int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.items[key] = value
}

func (r *Registry) Get(key string) (int, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	value, ok := r.items[key]

	return value, ok
}

// Snapshot copies the map while holding a read lock, so callers get a value
// they can use without holding the lock themselves.
func (r *Registry) Snapshot() map[string]int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	snapshot := make(map[string]int, len(r.items))
	for key, value := range r.items {
		snapshot[key] = value
	}

	return snapshot
}

// InitOnce runs its setup exactly once, no matter how many callers arrive.
type InitOnce struct {
	once  sync.Once
	value string
	calls int
}

func (i *InitOnce) Get() string {
	i.once.Do(func() {
		i.value = "ready"
		i.calls++
	})

	return i.value
}

// parallel starts n goroutines and waits until every one of them finishes.
func parallel(n int, work func(int)) {
	var wg sync.WaitGroup
	wg.Add(n)

	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			work(i)
		}(i)
	}

	wg.Wait()
}

func main() {
	unsafe := &UnsafeCounter{}
	parallel(1000, func(int) { unsafe.Inc() })
	fmt.Println("unsafe counter (a race):", unsafe.Value())

	safe := &Counter{}
	parallel(1000, func(int) { safe.Inc() })
	fmt.Println("safe counter:", safe.Value())

	registry := NewRegistry()
	parallel(100, func(i int) {
		key := fmt.Sprintf("k%02d", i)
		registry.Set(key, i)

		if value, ok := registry.Get(key); ok && value != i {
			fmt.Println("unexpected value for", key, value)
		}
	})
	fmt.Println("registry size:", len(registry.Snapshot()))

	initOnce := &InitOnce{}
	parallel(50, func(int) { _ = initOnce.Get() })
	fmt.Println("once value:", initOnce.Get(), "init calls:", initOnce.calls)
}
