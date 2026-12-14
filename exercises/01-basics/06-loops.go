//go:build ignore

// Example 06: loops. Go has only one loop keyword: for.
// Run: go run ./exercises/01-basics/06-loops.go
package main

import "fmt"

func main() {
	// 1. Classic: start; condition; step
	for i := 1; i <= 3; i++ { // i++ means i = i + 1
		fmt.Println("classic", i)
	}

	// 2. Only a condition (other languages call this "while")
	n := 100
	for n > 10 {
		n /= 2 // same as n = n / 2
	}
	fmt.Println("n is", n)

	// 3. Forever, until break
	count := 0
	for {
		count++
		if count == 2 {
			continue // skip to the next turn
		}
		if count > 4 {
			break // leave the loop
		}
		fmt.Println("count", count)
	}

	// 4. Repeat a number of times: i is 0, 1, 2
	for i := range 3 {
		fmt.Println("range", i)
	}
}

// Try this:
//   1. Print the 7 times table.
//   2. Print a triangle of * using a loop inside a loop.
