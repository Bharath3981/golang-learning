//go:build ignore

// Example 13: maps store key -> value pairs.
// Run: go run ./exercises/01-basics/13-maps.go
package main

import "fmt"

func main() {
	ages := map[string]int{"Asha": 30, "Ravi": 25}

	ages["Meena"] = 41 // add or change
	delete(ages, "Ravi")

	fmt.Println(ages["Asha"], len(ages))

	// A missing key gives the zero value. ok tells you whether it was there.
	age, ok := ages["Ravi"]
	fmt.Println(age, ok) // 0 false

	// The order of a map loop is random.
	for name, a := range ages {
		fmt.Println(name, a)
	}
}

// Try this:
//   1. Count how often each letter appears in "banana".
