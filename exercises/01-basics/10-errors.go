//go:build ignore

// Example 10: Go reports problems by returning an error value.
// Run: go run ./exercises/01-basics/10-errors.go
package main

import (
	"errors"
	"fmt"
	"strconv" // converts between strings and numbers
)

// errTooYoung is a named error that callers can check for.
var errTooYoung = errors.New("too young")

// checkAge returns nil (meaning "no error") when all is well.
func checkAge(age int) error {
	if age < 18 {
		return errTooYoung
	}
	return nil
}

func main() {
	for _, text := range []string{"25", "12", "abc"} {
		age, err := strconv.Atoi(text) // Atoi: text to int
		if err != nil {                // always check the error first
			fmt.Println("not a number:", err)
			continue
		}

		err = checkAge(age)
		if errors.Is(err, errTooYoung) {
			fmt.Println(age, "is", err)
			continue
		}
		fmt.Println(age, "is allowed")
	}

	fmt.Println("as text: " + strconv.Itoa(42)) // Itoa: int to text
}

// Try this:
//   1. Add "-5" to the list and return a new error for negative ages.
