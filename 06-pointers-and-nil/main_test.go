package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBrokenAndWorkingIncrement(t *testing.T) {
	n := 10
	brokenIncrement(n)
	assert.Equal(t, 10, n, "a value parameter is a copy")

	increment(&n)
	assert.Equal(t, 11, n, "a pointer parameter reaches the original")

	increment(nil)
	assert.Equal(t, 11, n, "nil pointer is ignored")
}

func TestAddressAndDereference(t *testing.T) {
	n := 10
	p := &n

	assert.Same(t, &n, p)
	assert.Equal(t, 10, *p)

	*p = 20
	assert.Equal(t, 20, n)
}

func TestNilPointer(t *testing.T) {
	var missing *int

	assert.Nil(t, missing)
	assert.True(t, missing == nil)
}

func TestSettingsApply(t *testing.T) {
	s := DefaultSettings()
	require.NotNil(t, s)

	assert.Equal(t, "dark", s.Theme)
	assert.Equal(t, 50, s.Volume)
	assert.Equal(t, "theme=dark volume=50", s.Describe())

	assert.NoError(t, Apply(s, "light", 80))
	assert.Equal(t, "theme=light volume=80", s.Describe(), "Go dereferences s.Theme automatically")
}

func TestNilSettings(t *testing.T) {
	var absent *Settings

	assert.Equal(t, "<nil settings>", absent.Describe())
	assert.Error(t, Apply(absent, "dark", 10))
}

func TestEnsureMap(t *testing.T) {
	var counts map[string]int
	assert.Nil(t, counts)

	counts = ensureMap(counts)
	require.NotNil(t, counts)

	counts["go"]++
	assert.Equal(t, 1, counts["go"])

	existing := map[string]int{"is": 2}
	assert.Equal(t, existing, ensureMap(existing), "an existing map is reused")
}

func TestNilSliceCanAppend(t *testing.T) {
	var words []string
	assert.Nil(t, words)
	assert.Empty(t, words)

	words = append(words, "go")
	assert.Equal(t, []string{"go"}, words)
}
