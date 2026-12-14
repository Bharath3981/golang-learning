//go:build ignore

// Example 02: variables. A variable is a named box that holds a value.
// Run: go run ./exercises/01-basics/02-variables.go
package main

import "fmt"

func main() {
	var name string = "Asha" // long form: var, name, type, value
	var age = 30             // the type (int) is worked out from the value
	city := "Pune"           // short form, only allowed inside a function

	fmt.Println(name, age, city)

	age = 31 // = changes an existing variable; := creates a new one
	fmt.Println("next year:", age)

	// Variables with no value get a "zero value".
	var count int     // 0
	var price float64 // 0
	var label string  // "" (empty text)
	var ready bool    // false
	fmt.Println(count, price, label, ready)

	a, b := 1, 2 // several variables at once
	a, b = b, a  // swap them
	fmt.Println(a, b)
}

// Try this:
//   1. Write age = "old" and read the error. A variable never changes type.
//   2. Declare a variable and do not use it. Go refuses to compile.
