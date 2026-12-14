//go:build ignore

// Example 07: switch picks one branch out of many.
// Run: go run ./exercises/01-basics/07-switch.go
package main

import "fmt"

func main() {
	day := "sat"

	// Only the matching case runs. No "break" is needed.
	switch day {
	case "sat", "sun": // one case can list several values
		fmt.Println("weekend")
	case "fri":
		fmt.Println("almost there")
	default: // runs when nothing else matches
		fmt.Println("work day")
	}

	// A switch with no value: the first true case wins.
	speed := 72
	switch {
	case speed > 100:
		fmt.Println("too fast")
	case speed > 60:
		fmt.Println("highway speed")
	default:
		fmt.Println("city speed")
	}
}

// Try this:
//   1. Change day and speed.
//   2. Swap the two speed cases, set speed to 120, and explain the output.
