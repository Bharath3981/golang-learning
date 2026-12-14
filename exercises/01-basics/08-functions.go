//go:build ignore

// Example 08: functions are named, reusable pieces of code.
// Run: go run ./exercises/01-basics/08-functions.go
package main

import "fmt"

// greet takes one input and returns nothing.
func greet(name string) {
	fmt.Println("Hello,", name)
}

// add takes two ints and returns an int. "a, b int" means both are ints.
func add(a, b int) int {
	return a + b
}

// rectangle returns TWO values.
func rectangle(w, h int) (int, int) {
	return w * h, 2 * (w + h)
}

// parts uses named results. The bare return sends back their current values.
func parts(seconds int) (min, sec int) {
	min = seconds / 60
	sec = seconds % 60
	return
}

func main() {
	greet("Ravi")

	sum := add(2, 3)
	fmt.Println("sum", sum)

	area, perimeter := rectangle(4, 5)
	fmt.Println(area, perimeter)

	onlyArea, _ := rectangle(2, 2) // _ throws away a value you do not need
	fmt.Println(onlyArea)

	m, s := parts(130)
	fmt.Println(m, "min", s, "sec")
}

// Try this:
//   1. Write multiply(a, b int) int and call it.
//   2. Make rectangle also return whether the shape is a square.
