// Example 5: printing with the fmt package.
//
// Run it from the repo root:
//
//	go run ./basics/05-printing
package main

import "fmt"

type user struct {
	Name string
	Age  int
}

func main() {
	name, age := "Bharath", 30

	// Println: spaces between arguments, newline at the end.
	fmt.Println("Hi", name, age)

	// Print: no newline, spaces only between non-string operands.
	fmt.Print("no newline here, ")
	fmt.Print("so this continues the line\n")

	// Printf: a format string with verbs.
	fmt.Printf("%s is %d years old\n", name, age)

	// Sprintf: same as Printf but returns the string instead of printing.
	s := fmt.Sprintf("pi is about %.2f", 3.14159)
	fmt.Println(s)

	u := user{Name: "Bharath", Age: 30}
	fmt.Printf("%%v   -> %v\n", u)  // {Bharath 30}
	fmt.Printf("%%+v  -> %+v\n", u) // {Name:Bharath Age:30}
	fmt.Printf("%%#v  -> %#v\n", u) // main.user{Name:"Bharath", Age:30}
	fmt.Printf("%%T   -> %T\n", u)  // main.user

	fmt.Printf("%%d   -> %d\n", 42)       // 42
	fmt.Printf("%%5d  -> [%5d]\n", 42)    // [   42] padded to width 5
	fmt.Printf("%%05d -> [%05d]\n", 42)   // [00042] zero padded
	fmt.Printf("%%b   -> %b\n", 5)        // 101 binary
	fmt.Printf("%%x   -> %x\n", 255)      // ff hex
	fmt.Printf("%%f   -> %f\n", 3.5)      // 3.500000
	fmt.Printf("%%.1f -> %.1f\n", 3.56)   // 3.6
	fmt.Printf("%%s   -> %s\n", "go")     // go
	fmt.Printf("%%q   -> %q\n", "go")     // "go" with quotes
	fmt.Printf("%%t   -> %t\n", true)     // true
	fmt.Printf("%%c   -> %c\n", 'G')      // G (a rune as a character)
	fmt.Printf("%%p   -> %p\n", &u)       // 0xc000... a pointer address
	fmt.Printf("%%-6s -> [%-6s]\n", "go") // [go    ] left aligned
}
