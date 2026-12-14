package greet

import "strings"

// Shout lives in a different file but the same package (same folder), so it
// can call Hello and punctuation directly, without any import.
func Shout(name string) string {
	return strings.ToUpper(Hello(name))
}
