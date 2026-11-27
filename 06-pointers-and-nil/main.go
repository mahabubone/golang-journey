// Package main explores pointers, pointer receivers, and nil in Go.
package main

import (
	"errors"
	"fmt"
)

// Settings is a small struct we pass by pointer.
type Settings struct {
	Theme  string
	Volume int
}

// DefaultSettings returns a pointer. Taking the address of a literal is safe:
// Go keeps the value alive for as long as the pointer refers to it.
func DefaultSettings() *Settings {
	return &Settings{Theme: "dark", Volume: 50}
}

// Apply changes the original settings and guards against a nil pointer.
func Apply(s *Settings, theme string, volume int) error {
	if s == nil {
		return errors.New("settings is nil")
	}

	s.Theme = theme
	s.Volume = volume

	return nil
}

// Describe is a pointer-receiver method that tolerates a nil receiver.
func (s *Settings) Describe() string {
	if s == nil {
		return "<nil settings>"
	}

	return fmt.Sprintf("theme=%s volume=%d", s.Theme, s.Volume)
}

// brokenIncrement returns a new value; the caller's variable stays unchanged.
func brokenIncrement(n int) int {
	return n + 1
}

// increment gets the address and changes the caller's value. A nil pointer is
// ignored instead of causing a panic.
func increment(n *int) {
	if n == nil {
		return
	}

	*n++
}

// ensureMap returns a writable map, replacing a nil map with a fresh one.
func ensureMap(m map[string]int) map[string]int {
	if m == nil {
		return make(map[string]int)
	}

	return m
}

func main() {
	n := 10
	fmt.Println("brokenIncrement returns:", brokenIncrement(n), "n is still:", n)

	increment(&n)
	fmt.Println("after increment(&n):", n)

	p := &n
	*p = 20
	fmt.Println("address:", p, "value:", *p, "n:", n)

	var missing *int
	fmt.Println("missing == nil:", missing == nil)

	s := DefaultSettings()
	fmt.Println("start:", s.Describe())

	_ = Apply(s, "light", 80)
	fmt.Println("applied:", s.Describe())

	var absent *Settings
	fmt.Println("absent:", absent.Describe())
	fmt.Println("apply to nil:", Apply(absent, "dark", 10))

	var counts map[string]int
	counts = ensureMap(counts)
	counts["go"]++
	fmt.Println("counts:", counts)

	var words []string
	words = append(words, "go")
	fmt.Println("words:", words)
}
