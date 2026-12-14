//go:build ignore

// Example 03: basic types, arithmetic and type conversion.
// Run: go run ./exercises/01-basics/03-types.go
package main

import "fmt"

func main() {
	apples := 7    // int: whole number
	weight := 2.5  // float64: decimal number
	fresh := true  // bool: true or false
	fruit := "fig" // string: text

	// Printf formats text. %d int, %f decimal, %t bool, %s string,
	// %v anything, %T the type. \n ends the line.
	fmt.Printf("%d %.2f %t %s\n", apples, weight, fresh, fruit)
	fmt.Printf("%v is a %T\n", weight, weight)

	fmt.Println(apples + 2) // 9
	fmt.Println(apples - 2) // 5
	fmt.Println(apples * 2) // 14
	fmt.Println(apples / 2) // 3, because int / int drops the fraction
	fmt.Println(apples % 2) // 1, the remainder

	// Go never mixes types for you. Convert explicitly.
	total := float64(apples) * weight
	fmt.Println(total)      // 17.5
	fmt.Println(int(total)) // 17, the fraction is cut off, not rounded
}

// Try this:
//   1. Remove float64( ) from the total line and read the error.
//   2. Print float64(apples) / 2.
