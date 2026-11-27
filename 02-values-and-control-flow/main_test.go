package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToFahrenheit(t *testing.T) {
	tests := []struct {
		name string
		in   celsius
		want float64
	}{
		{name: "freezing", in: 0, want: 32},
		{name: "boiling", in: 100, want: 212},
		{name: "same at minus forty", in: -40, want: -40},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.InDelta(t, tt.want, toFahrenheit(tt.in), 0.0001)
		})
	}
}

func TestLevelFor(t *testing.T) {
	tests := []struct {
		name string
		in   celsius
		want int
	}{
		{name: "below zero", in: -0.01, want: levelFreezing},
		{name: "exactly zero", in: 0, want: levelFreezing},
		{name: "just above zero", in: 0.01, want: levelCold},
		{name: "ten", in: 10, want: levelMild},
		{name: "twenty", in: 20, want: levelWarm},
		{name: "thirty", in: 30, want: levelHot},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, levelFor(tt.in))
		})
	}
}

func TestLevelName(t *testing.T) {
	tests := []struct {
		name string
		in   int
		want string
	}{
		{name: "freezing", in: levelFreezing, want: "freezing"},
		{name: "cold", in: levelCold, want: "cold"},
		{name: "mild", in: levelMild, want: "mild"},
		{name: "warm", in: levelWarm, want: "warm"},
		{name: "hot", in: levelHot, want: "hot"},
		{name: "unknown", in: 99, want: "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, levelName(tt.in))
		})
	}
}

func TestDescribe(t *testing.T) {
	got := describe(0)

	require.NotEmpty(t, got)
	assert.Equal(t, "0.0°C = 32.0°F (freezing)", got)
}

func TestReport(t *testing.T) {
	got := report([]celsius{-5, 38})
	want := "-5.0°C = 23.0°F (freezing)\n38.0°C = 100.4°F (hot)"

	assert.Equal(t, want, got)
}
