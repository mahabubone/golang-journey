package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerate(t *testing.T) {
	assert.Equal(t, []int{1, 2, 3}, collect(generate(1, 2, 3)))
	assert.Empty(t, collect(generate()))
}

func TestSquare(t *testing.T) {
	assert.Equal(t, []int{4, 9, 16}, collect(square(generate(2, 3, 4))))
}

func TestPipeline(t *testing.T) {
	assert.Equal(t, 30, pipeline(1, 2, 3, 4))
}

func TestBuffered(t *testing.T) {
	assert.Equal(t, []int{1, 2}, buffered())
}

func TestTrySend(t *testing.T) {
	ch := make(chan int, 1)

	require.True(t, trySend(ch, 10))
	assert.False(t, trySend(ch, 20), "a full channel must take the default branch")
	assert.Equal(t, 10, <-ch)
}

func TestFirstValue(t *testing.T) {
	a := make(chan int, 1)
	b := make(chan int, 1)
	a <- 7

	got, ok := firstValue(a, b)
	assert.True(t, ok)
	assert.Equal(t, 7, got)
}

func TestFirstValueTimeout(t *testing.T) {
	got, ok := firstValue(make(chan int), make(chan int))

	assert.False(t, ok)
	assert.Equal(t, 0, got)
}
