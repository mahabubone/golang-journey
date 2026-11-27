// Package main is the first stop on the Go learning journey: a tiny program
// with one function that is easy to test.
package main

import "fmt"

// greet returns a friendly greeting. An empty name defaults to "world".
func greet(name string) string {
	if name == "" {
		name = "world"
	}

	return "Hello, " + name + "!"
}

func main() {
	fmt.Println(greet(""))
}
