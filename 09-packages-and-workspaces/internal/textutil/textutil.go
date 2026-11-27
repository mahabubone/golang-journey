// Package textutil provides small string helpers used by this module.
package textutil

import "strings"

// Title capitalizes the first letter of each word. It is exported, so other
// packages in the module can call it.
func Title(s string) string {
	words := strings.Fields(s)

	for i, word := range words {
		words[i] = strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
	}

	return strings.Join(words, " ")
}

// clean collapses whitespace. It is unexported: only this package may use it.
func clean(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// Normalize is exported and uses the private helper internally.
func Normalize(s string) string {
	return Title(clean(s))
}
