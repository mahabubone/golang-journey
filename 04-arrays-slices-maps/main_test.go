package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWordsFrom(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
	}{
		// strings.Fields returns an empty (non-nil) slice, not nil.
		{name: "empty", text: "", want: []string{}},
		{name: "mixed case", text: "Go is GO", want: []string{"go", "is", "go"}},
		{name: "extra spaces", text: "  go   is  ", want: []string{"go", "is"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, wordsFrom(tt.text))
		})
	}
}

func TestCountWords(t *testing.T) {
	got := countWords([]string{"go", "is", "go"})

	assert.Equal(t, map[string]int{"go": 2, "is": 1}, got)
}

func TestLookup(t *testing.T) {
	counts := map[string]int{"go": 5}

	n, ok := lookup(counts, "go")
	assert.Equal(t, 5, n)
	assert.True(t, ok)

	n, ok = lookup(counts, "missing")
	assert.Equal(t, 0, n)
	assert.False(t, ok)
}

func TestTopWords(t *testing.T) {
	counts := map[string]int{"go": 5, "is": 2, "and": 1, "fun": 1}

	assert.Equal(t, []wordCount{{"go", 5}, {"is", 2}, {"and", 1}}, topWords(counts, 3))
	assert.Len(t, topWords(counts, 99), 4)
}

func TestAppendAndCopy(t *testing.T) {
	base := []int{1, 2, 3}
	appended, copied := appendAndCopy(base, 4, 5)

	assert.Equal(t, []int{1, 2, 3}, base)
	assert.Equal(t, []int{1, 2, 3, 4, 5}, appended)
	assert.Equal(t, []int{1, 2, 3, 4, 5}, copied)
	assert.Len(t, appended, 5)

	copied[0] = 42
	assert.Equal(t, 1, appended[0], "copy must not share storage with appended")
}

func TestModifyArrayVsSlice(t *testing.T) {
	arr := [3]int{1, 2, 3}
	modifyArray(arr)
	assert.Equal(t, [3]int{1, 2, 3}, arr, "arrays are values")

	s := []int{1, 2, 3}
	modifySlice(s)
	assert.Equal(t, []int{99, 2, 3}, s, "slices share a backing array")
}

func TestWindowSharesStorage(t *testing.T) {
	s := []int{1, 2, 3, 4}
	w := window(s, 1, 3)
	require.Len(t, w, 2)

	assert.Equal(t, []int{2, 3}, w)

	w[0] = 77
	assert.Equal(t, []int{1, 77, 3, 4}, s)
}
