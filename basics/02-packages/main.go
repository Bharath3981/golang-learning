// Example 2: packages, folders, and exported vs unexported names.
//
// Run it from the repo root:
//
//	go run ./basics/02-packages
package main

import (
	"fmt"

	// Import path = module path (from go.mod) + folder path.
	"github.com/Bharath3981/golang-learning/basics/02-packages/greet"
)

func main() {
	fmt.Println(greet.Hello("Bharath")) // Hi Bharath!
	fmt.Println(greet.Shout("Bharath")) // HI BHARATH!
	fmt.Println(greet.Prefix)           // Hi

	// The next line would not compile: punctuation is unexported.
	// fmt.Println(greet.punctuation())
}
