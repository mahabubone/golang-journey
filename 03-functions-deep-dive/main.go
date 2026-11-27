// Package main explores Go's function features: multiple and named returns,
// variadic parameters, function values, closures, defer, and recursion.
package main

import "fmt"

// operation is a named function type. Passing one lets callers choose behavior.
type operation func(int, int) int

func add(a, b int) int      { return a + b }
func subtract(a, b int) int { return a - b }
func multiply(a, b int) int { return a * b }

// apply takes a function as a value — a higher-order function.
func apply(op operation, a, b int) int {
	return op(a, b)
}

// divide returns two values. The caller must check ok before using quotient.
func divide(a, b int) (quotient int, ok bool) {
	if b == 0 {
		return 0, false
	}

	return a / b, true
}

// sum accepts any number of arguments. Inside the function, values is a slice.
func sum(values ...int) int {
	total := 0

	for _, v := range values {
		total += v
	}

	return total
}

// splitSum uses named results and a naked return. Explicit returns are usually
// clearer; this exists so you can see the syntax and decide for yourself.
func splitSum(values ...int) (total int, count int) {
	total = sum(values...)
	count = len(values)
	return
}

// newCounter returns a closure: the returned function keeps access to n even
// after newCounter has finished running.
func newCounter() func() int {
	n := 0

	return func() int {
		n++
		return n
	}
}

// factorial calls itself until it reaches the base case.
func factorial(n int) int {
	if n <= 1 {
		return 1
	}

	return n * factorial(n-1)
}

// trace returns a function meant for defer. The call to trace itself prints
// "enter" now; the returned function prints "leave" when it is deferred.
func trace(name string) func() {
	fmt.Println("enter", name)

	return func() {
		fmt.Println("leave", name)
	}
}

// deferOrder is used by the tests to show that deferred calls run in reverse
// (last in, first out) order.
func deferOrder() (order []string) {
	defer func() { order = append(order, "first") }()
	defer func() { order = append(order, "second") }()

	return
}

func main() {
	defer trace("main")()

	fmt.Println("add:", apply(add, 3, 4))
	fmt.Println("subtract:", apply(subtract, 10, 4))
	fmt.Println("multiply:", apply(multiply, 6, 7))

	q, ok := divide(10, 2)
	fmt.Printf("divide(10, 2) = %d, ok=%t\n", q, ok)
	q, ok = divide(10, 0)
	fmt.Printf("divide(10, 0) = %d, ok=%t\n", q, ok)

	fmt.Println("sum:", sum(1, 2, 3, 4))
	total, count := splitSum(5, 6, 7)
	fmt.Printf("splitSum: total=%d count=%d\n", total, count)

	fmt.Println("factorial(5):", factorial(5))

	next := newCounter()
	fmt.Println("counter:", next(), next(), next())
}
