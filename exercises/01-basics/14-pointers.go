//go:build ignore

// Example 14: a pointer holds the address of a variable.
// Run: go run ./exercises/01-basics/14-pointers.go
package main

import "fmt"

// byValue gets a COPY of the number.
func byValue(n int) { n = 100 }

// byPointer gets the address, so it can change the original.
func byPointer(n *int) { *n = 100 } // *n means "the value at that address"

func main() {
	x := 5

	byValue(x)
	fmt.Println(x) // 5

	byPointer(&x)  // &x means "the address of x"
	fmt.Println(x) // 100
}

// Try this:
//   1. Write swap(a, b *int) that exchanges two numbers.
