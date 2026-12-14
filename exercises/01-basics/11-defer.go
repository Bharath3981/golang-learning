//go:build ignore

// Example 11: defer delays a call until the surrounding function ends.
// Run: go run ./exercises/01-basics/11-defer.go
package main

import "fmt"

func work() {
	defer fmt.Println("3. cleanup A (deferred first, runs last)")
	defer fmt.Println("2. cleanup B (deferred last, runs first)")
	fmt.Println("1. working")
}

func values() {
	x := 1
	defer func(x int) { // x is passed by value now
		fmt.Println("deferred sees", x) // read at the end: 2
	}(x) // pass x by value now: 1
	x = 2
	fmt.Println("x is now", x)
}

func main() {
	work()
	values()
}

// Try this:
//   1. Add a third defer to work and predict the order before running.
