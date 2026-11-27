package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGreet(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "default world", input: "", want: "Hello, world!"},
		{name: "named gopher", input: "Gopher", want: "Hello, Gopher!"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := greet(tt.input)

			require.NotEmpty(t, got)
			assert.Equal(t, tt.want, got)
		})
	}
}
