package main

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunCompletes(t *testing.T) {
	results, err := run(context.Background(), 0, 1, 2, 3, 4)

	require.NoError(t, err)
	assert.Equal(t, []int{1, 4, 9, 16}, results)
}

func TestCancelStopsWork(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	results, err := run(ctx, 0, 1, 2, 3, 4, 5)

	require.ErrorIs(t, err, context.Canceled)
	assert.Less(t, len(results), 5, "canceled work must not process every job")
}

func TestTimeoutStopsWork(t *testing.T) {
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer stop()

	results, err := run(ctx, 20*time.Millisecond, 1, 2, 3, 4, 5)

	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Less(t, len(results), 5)
}

func TestDeadlineStopsWork(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(5*time.Millisecond))
	defer cancel()

	_, err := run(ctx, 20*time.Millisecond, 1, 2, 3)

	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestDerivedCancellation(t *testing.T) {
	parent, cancelParent := context.WithCancel(context.Background())
	child, cancelChild := context.WithCancel(parent)
	defer cancelChild()

	require.NoError(t, child.Err())
	cancelParent()

	<-child.Done()
	assert.ErrorIs(t, child.Err(), context.Canceled)
}

func TestWithValue(t *testing.T) {
	ctx := withUser(context.Background(), "ada")

	assert.Equal(t, "ada", userFrom(ctx))
	assert.Empty(t, userFrom(context.Background()))
}
