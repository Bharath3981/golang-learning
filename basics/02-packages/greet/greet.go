// Package greet is a tiny library package used by basics/02-packages.
//
// Names that start with an Uppercase letter are exported (visible to other
// packages). Names that start with a lowercase letter are private to this
// package.
package greet

// Prefix is exported, so other packages can read it as greet.Prefix.
const Prefix = "Hi"

// Hello is exported. Other packages call it as greet.Hello("name").
func Hello(name string) string {
	return Prefix + " " + name + punctuation()
}

// punctuation is unexported. Only code inside package greet can call it.
func punctuation() string {
	return "!"
}
