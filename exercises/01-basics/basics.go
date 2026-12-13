// Package basics covers Week 1: functions, multiple returns, variadics,
// zero values, switch, and defer.
//
// Replace each TODO body so that `go test ./exercises/01-basics/` passes.
package basics

import "errors"

// ErrDivideByZero is returned by Divide when the divisor is zero.
var ErrDivideByZero = errors.New("divide by zero")

// Sum returns the sum of all its arguments (variadic). Sum() == 0.
func Sum(nums ...int) int {
	// TODO
	return 0
}

// MinMax returns the smallest and largest values in nums.
// ok is false when nums is empty (and min/max are zero values).
func MinMax(nums []int) (min, max int, ok bool) {
	// TODO
	return
}

// Divide returns the quotient and remainder of a / b.
// It returns ErrDivideByZero when b == 0.
func Divide(a, b int) (quotient, remainder int, err error) {
	// TODO
	return
}

// FizzBuzz returns the strings for 1..n: "Fizz" for multiples of 3,
// "Buzz" for multiples of 5, "FizzBuzz" for both, otherwise the number.
// Hint: use a tagless switch and strconv.Itoa.
func FizzBuzz(n int) []string {
	// TODO
	return nil
}

// Grade maps a score (0..100) to a letter: >=90 "A", >=80 "B", >=70 "C",
// >=60 "D", otherwise "F". Scores outside 0..100 return "invalid".
func Grade(score int) string {
	// TODO
	return ""
}

// DeferOrder returns the order in which n deferred calls run.
// Each iteration i (0..n-1) should `defer` appending i to the result.
// Hint: use a named result so deferred functions can modify it.
// DeferOrder(3) == []int{2, 1, 0}
func DeferOrder(n int) (order []int) {
	// TODO
	return
}
