// Example 4: syntax rules that surprise newcomers.
//
// Run it from the repo root:
//
//	go run ./basics/04-syntax
package main

import "fmt"

/*
Block comments look like this.
Most Go code uses // line comments, even for long notes.
*/

// Greeting is a package-level constant. Top level of a file may only hold
// declarations: package, import, const, var, type, func.
const Greeting = "Hello"

func main() {
	// 1. Semicolons are inserted automatically at the end of a line, so the
	//    opening brace must stay on the same line as func/if/for.
	if true {
		fmt.Println("brace on the same line: ok")
	}

	// 2. Interpreted string: double quotes, escapes like \n and \t work.
	interpreted := "line one\n\tline two (indented)"
	fmt.Println(interpreted)

	// 3. Raw string: backticks, no escapes, can span lines.
	raw := `C:\no\escapes\here
second line kept as-is`
	fmt.Println(raw)

	// 4. Single quotes are a rune (one Unicode character), not a string.
	r := 'G'
	fmt.Println(r)         // 71 (its Unicode code point)
	fmt.Println(string(r)) // G

	// 5. Unused local variables are compile errors.
	sketch := 10
	_ = sketch // the blank identifier "uses" it while you're still sketching

	// 6. You may write ";" to put two statements on one line, but gofmt
	//    splits them onto separate lines, so Go code never shows semicolons.
	a := 1
	b := 2
	fmt.Println(a+b, Greeting)
}
