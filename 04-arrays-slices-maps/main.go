// Package main explores arrays, slices, and maps with a small word-frequency
// analyzer and a few experiments with shared backing storage.
package main

import (
	"fmt"
	"sort"
	"strings"
)

// wordCount pairs a word with its frequency so the pairs can be sorted.
type wordCount struct {
	word  string
	count int
}

// wordsFrom splits text into lowercase words.
func wordsFrom(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

// countWords counts how often each word appears.
func countWords(words []string) map[string]int {
	counts := make(map[string]int, len(words))

	for _, w := range words {
		counts[w]++
	}

	return counts
}

// lookup uses the comma-ok form to tell a missing word from a zero count.
func lookup(counts map[string]int, word string) (int, bool) {
	n, ok := counts[word]
	return n, ok
}

// topWords returns the n most frequent words, sorted by count and then word.
func topWords(counts map[string]int, n int) []wordCount {
	pairs := make([]wordCount, 0, len(counts))

	for w, c := range counts {
		pairs = append(pairs, wordCount{word: w, count: c})
	}

	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count == pairs[j].count {
			return pairs[i].word < pairs[j].word
		}

		return pairs[i].count > pairs[j].count
	})

	if len(pairs) < n {
		n = len(pairs)
	}

	return pairs[:n]
}

// appendAndCopy shows that copy makes an independent slice, while append may
// reuse the original backing array. The returned appended slice is the one to use.
func appendAndCopy(base []int, more ...int) (appended []int, copied []int) {
	appended = append(base, more...)
	copied = make([]int, len(appended))
	copy(copied, appended)

	return appended, copied
}

// modifyArray takes an array by value, so the caller's array is untouched.
func modifyArray(a [3]int) {
	a[0] = 99
}

// modifySlice takes a slice header by value, but both headers point at the
// same backing array, so the caller sees the change.
func modifySlice(s []int) {
	s[0] = 99
}

// window returns a sub-slice that shares storage with s.
func window(s []int, low, high int) []int {
	return s[low:high]
}

func main() {
	text := "go is go and go is fun go go"
	words := wordsFrom(text)
	counts := countWords(words)

	fmt.Println("words:", words)
	fmt.Println("unique:", len(counts))

	for _, pair := range topWords(counts, 3) {
		fmt.Printf("%-6s %d\n", pair.word, pair.count)
	}

	n, ok := lookup(counts, "go")
	fmt.Printf("lookup(go) = %d, ok=%t\n", n, ok)
	n, ok = lookup(counts, "missing")
	fmt.Printf("lookup(missing) = %d, ok=%t\n", n, ok)

	base := []int{1, 2, 3}
	appended, copied := appendAndCopy(base, 4, 5)
	fmt.Println("base:", base, "appended:", appended, "copied:", copied)
	copied[0] = 42
	fmt.Println("base after changing copy:", base)

	arr := [3]int{1, 2, 3}
	modifyArray(arr)
	fmt.Println("array after modifyArray:", arr)
	modifySlice(base)
	fmt.Println("slice after modifySlice:", base)

	w := window(base, 1, 3)
	w[0] = 77
	fmt.Println("base after changing window:", base)
}
