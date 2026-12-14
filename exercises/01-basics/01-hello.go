//go:build ignore

// Example 01: the smallest Go program.
// Run: go run ./exercises/01-basics/01-hello.go
package main // "main" makes this a program you can run

import "fmt" // fmt is the package for printing text

// main is where the program starts.
func main() {
	fmt.Println("Hello, Go!")             // Println prints and then starts a new line
	fmt.Println("I am", 1, "day into Go") // commas print several values with spaces between
	fmt.Print("no new line here... ")     // Print does not add a new line
	fmt.Print("same line\n")              // \n means "new line"
}

// Try this:
//   1. Print your own name.
//   2. Remove the import line, run, and read the error message.
