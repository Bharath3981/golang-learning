//go:build ignore

// Example 15: read what the user types.
// Run: go run ./exercises/01-basics/15-input.go
package main

import (
	"bufio" // buffered reading
	"fmt"
	"os" // access to the keyboard (os.Stdin) and more
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("What is your name? ")
	line, err := reader.ReadString('\n') // read until Enter is pressed
	if err != nil {
		fmt.Println("could not read:", err)
		return // stop main early
	}

	name := strings.TrimSpace(line) // remove the newline and spaces
	fmt.Printf("Nice to meet you, %s. Your name has %d bytes.\n", name, len(name))
}

// Try this:
//   1. Also ask for an age and convert it with strconv.Atoi.
