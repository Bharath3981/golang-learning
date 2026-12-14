//go:build ignore

// Example 05: making decisions with if.
// Run: go run ./exercises/01-basics/05-if-else.go
package main

import (
	"errors"
	"fmt"
)

func main() {
	result, err := divide(10, 5)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}
}


func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil // nil = success
}

// Try this:
//   1. Change temp to 40, then 10.
//   2. Print "leap year" or not for a year (rules use % 4, % 100, % 400).
