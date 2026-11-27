package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApply(t *testing.T) {
	tests := []struct {
		name string
		op   operation
		a, b int
		want int
	}{
		{name: "add", op: add, a: 3, b: 4, want: 7},
		{name: "subtract", op: subtract, a: 10, b: 4, want: 6},
		{name: "multiply", op: multiply, a: 6, b: 7, want: 42},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, apply(tt.op, tt.a, tt.b))
		})
	}
}

func TestDivide(t *testing.T) {
	tests := []struct {
		name   string
		a, b   int
		wantQ  int
		wantOK bool
	}{
		{name: "exact", a: 10, b: 2, wantQ: 5, wantOK: true},
		{name: "truncated", a: 7, b: 2, wantQ: 3, wantOK: true},
		{name: "divide by zero", a: 10, b: 0, wantQ: 0, wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q, ok := divide(tt.a, tt.b)
			assert.Equal(t, tt.wantQ, q)
			assert.Equal(t, tt.wantOK, ok)
		})
	}
}

func TestSum(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   int
	}{
		{name: "none", values: nil, want: 0},
		{name: "one", values: []int{7}, want: 7},
		{name: "many", values: []int{1, 2, 3, 4}, want: 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, sum(tt.values...))
		})
	}
}

func TestSplitSum(t *testing.T) {
	total, count := splitSum(5, 6, 7)

	assert.Equal(t, 18, total)
	assert.Equal(t, 3, count)
}

func TestFactorial(t *testing.T) {
	tests := []struct {
		in   int
		want int
	}{
		{in: 0, want: 1},
		{in: 1, want: 1},
		{in: 5, want: 120},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("factorial(%d)", tt.in), func(t *testing.T) {
			assert.Equal(t, tt.want, factorial(tt.in))
		})
	}
}

func TestCounter(t *testing.T) {
	next := newCounter()
	require.NotNil(t, next)

	assert.Equal(t, 1, next())
	assert.Equal(t, 2, next())
	assert.Equal(t, 3, next())

	// Each closure keeps its own captured n.
	other := newCounter()
	assert.Equal(t, 1, other())
	assert.Equal(t, 4, next())
}

func TestDeferOrder(t *testing.T) {
	assert.Equal(t, []string{"second", "first"}, deferOrder())
}
