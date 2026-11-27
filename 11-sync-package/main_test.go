package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCounterParallel(t *testing.T) {
	counter := &Counter{}

	parallel(1000, func(int) { counter.Inc() })

	assert.Equal(t, 1000, counter.Value())
}

func TestRegistryConcurrent(t *testing.T) {
	registry := NewRegistry()

	parallel(100, func(i int) {
		key := fmt.Sprintf("k%02d", i)
		registry.Set(key, i)
		_, _ = registry.Get(key) // concurrent reads while others write
	})

	snapshot := registry.Snapshot()
	require.Len(t, snapshot, 100)
	assert.Equal(t, 42, snapshot["k42"])
}

func TestSnapshotIsIsolated(t *testing.T) {
	registry := NewRegistry()
	registry.Set("a", 1)

	snapshot := registry.Snapshot()
	snapshot["a"] = 99

	value, ok := registry.Get("a")
	assert.True(t, ok)
	assert.Equal(t, 1, value, "mutating a snapshot must not change the registry")
}

func TestOnceRunsExactlyOnce(t *testing.T) {
	initOnce := &InitOnce{}

	parallel(50, func(int) {
		assert.Equal(t, "ready", initOnce.Get())
	})

	assert.Equal(t, 1, initOnce.calls)
}
