//go:build ignore

// Example 04: constants are values that can never change.
// Run: go run ./exercises/01-basics/04-constants.go
package main

import "fmt"

const pi = 3.14159 // a constant outside any function

// A group of constants. iota counts 0, 1, 2, ... inside the group.
const (
	Sunday  = iota // 0
	Monday         // 1
	Tuesday        // 2
)

func main() {
	const greeting = "Hi"

	radius := 3.0
	area := pi * radius * radius

	fmt.Println(greeting)
	fmt.Printf("area = %.2f\n", area)
	fmt.Println(Sunday, Monday, Tuesday)
}

// Try this:
//   1. Add pi = 3 inside main and read the error.
//   2. Add Wednesday to the group and print it.
