package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParsePortSuccess(t *testing.T) {
	tests := []struct {
		name     string
		line     string
		wantName string
		wantPort int
	}{
		{name: "simple", line: "http=80", wantName: "http", wantPort: 80},
		{name: "spaces", line: "  db = 5432  ", wantName: "db", wantPort: 5432},
		{name: "single digit", line: "x=1", wantName: "x", wantPort: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, port, err := parsePort(tt.line)
			require.NoError(t, err)
			assert.Equal(t, tt.wantName, name)
			assert.Equal(t, tt.wantPort, port)
		})
	}
}

func TestParsePortErrors(t *testing.T) {
	tests := []struct {
		name string
		line string
		want error
	}{
		{name: "empty", line: "", want: ErrEmptyInput},
		{name: "missing equals", line: "broken", want: ErrInvalidFormat},
		{name: "not an integer", line: "web=abc", want: ErrInvalidFormat},
		{name: "out of range", line: "api=70000", want: ErrInvalidNumber},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := parsePort(tt.line)
			assert.ErrorIs(t, err, tt.want)
		})
	}
}

func TestErrorAsFindsCustomType(t *testing.T) {
	_, _, err := parsePort("web=abc")

	var pe *ParseError
	require.ErrorAs(t, err, &pe)
	assert.Equal(t, "web=abc", pe.Input)
	assert.Equal(t, "port is not an integer", pe.Reason)
}

func TestParseAllWrapsLineNumber(t *testing.T) {
	_, err := parseAll([]string{"http=80", "web=abc"})
	require.Error(t, err)

	require.ErrorContains(t, err, "line 2")
	require.ErrorIs(t, err, ErrInvalidFormat)
	assert.Equal(t, "bad format", classify(err))
}

func TestClassify(t *testing.T) {
	_, _, emptyErr := parsePort("")
	_, _, numberErr := parsePort("api=70000")

	assert.Equal(t, "ok", classify(nil))
	assert.Equal(t, "nothing to parse", classify(emptyErr))
	assert.Equal(t, "bad number", classify(numberErr))
	assert.Equal(t, "unknown error", classify(assert.AnError))
}

func TestBadInput(t *testing.T) {
	_, err := parseAll([]string{"web=abc"})
	assert.Equal(t, "web=abc", badInput(err))
	assert.Empty(t, badInput(assert.AnError))
}
