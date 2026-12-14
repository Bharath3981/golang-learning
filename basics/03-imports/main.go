// Example 3: the different ways to import packages.
//
// Run it from the repo root:
//
//	go run ./basics/03-imports
package main

import (
	"fmt"     // standard library: formatted I/O
	"strings" // standard library: string helpers

	"math/rand" // the package name is the LAST path element: rand

	str "strconv" // alias: inside this file, strconv is called str

	_ "image/png" // blank import: runs the package's init() only, never used by name
)

func main() {
	// Always call through the package name.
	fmt.Println(strings.ToUpper("go"))   // GO
	fmt.Println(strings.Repeat("ab", 3)) // ababab

	// rand comes from "math/rand".
	fmt.Println("random 0..9:", rand.Intn(10))

	// str is our alias for strconv.
	fmt.Println(str.Itoa(42) + "!") // 42!

	n, err := str.Atoi("123")
	fmt.Println(n, err) // 123 <nil>

	// An unused import is a compile error. Try adding "os" to the import
	// list without using it and run the program to see the message.
}
