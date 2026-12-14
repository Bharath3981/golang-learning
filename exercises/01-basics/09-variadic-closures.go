//go:build ignore

// Example 09: any number of arguments, and functions as values.
// Run: go run ./exercises/01-basics/09-variadic-closures.go
package main

import "fmt"

// names ...string accepts zero or more strings. Inside, names is a slice (list).
func welcome(names ...string) {
	fmt.Println("guests:", len(names)) // len gives the number of items
	for _, name := range names {       // range gives (position, value)
		fmt.Println(" -", name)
	}
}

// counter returns a function. That function remembers count between calls.
// This is called a closure.
func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func main() {
	welcome()
	welcome("Asha", "Ravi")

	list := []string{"Meena", "John"}
	welcome(list...) // ... spreads a slice into separate arguments

	double := func(x int) int { return x * 2 } // a function stored in a variable
	fmt.Println(double(21))

	next := counter()
	fmt.Println(next(), next(), next()) // 1 2 3
}

// Try this:
//   1. Write a variadic function that multiplies all its numbers.
//   2. Create a second counter and see that it starts again at 1.
