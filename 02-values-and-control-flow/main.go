// Package main explores Go's basic types, variables, constants, and control
// flow by building a small temperature report.
package main

import (
	"fmt"
	"strings"
)

// celsius is a named type based on float64. It keeps the underlying
// representation but gives the value a clearer meaning.
type celsius float64

const (
	freezing celsius = 0
	boiling  celsius = 100
)

// These constants use iota: each one gets the next integer value, starting
// at zero. That makes the levels easy to renumber later.
const (
	levelFreezing = iota
	levelCold
	levelMild
	levelWarm
	levelHot
)

func toFahrenheit(c celsius) float64 {
	return float64(c)*9/5 + 32
}

// levelFor shows an if/else chain replaced by a switch with no expression:
// each case is a condition, evaluated from top to bottom.
func levelFor(c celsius) int {
	switch {
	case c <= 0:
		return levelFreezing
	case c < 10:
		return levelCold
	case c < 20:
		return levelMild
	case c < 30:
		return levelWarm
	default:
		return levelHot
	}
}

func levelName(level int) string {
	switch level {
	case levelFreezing:
		return "freezing"
	case levelCold:
		return "cold"
	case levelMild:
		return "mild"
	case levelWarm:
		return "warm"
	case levelHot:
		return "hot"
	default:
		return "unknown"
	}
}

func describe(c celsius) string {
	return fmt.Sprintf("%.1f°C = %.1f°F (%s)", float64(c), toFahrenheit(c), levelName(levelFor(c)))
}

// report loops over the readings and joins the formatted lines. Slices get
// their own topic later; here we only use range and append.
func report(readings []celsius) string {
	lines := []string{}

	for _, c := range readings {
		lines = append(lines, describe(c))
	}

	return strings.Join(lines, "\n")
}

func main() {
	readings := []celsius{-5, 4, 17.5, 26, 38}

	fmt.Println(report(readings))
	fmt.Println("Freezing point:", describe(freezing))
	fmt.Println("Boiling point:", describe(boiling))
}
