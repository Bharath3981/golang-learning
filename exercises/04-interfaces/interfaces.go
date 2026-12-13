// Package interfaces covers Week 4: implicit interfaces, small interfaces,
// fmt.Stringer, io.Writer, and sorting.
package interfaces

import "io"

// Shape is satisfied by any type with these two methods — no "implements".
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Circle and Square must satisfy Shape.
type Circle struct{ Radius float64 }
type Square struct{ Side float64 }

// TODO: add Area() and Perimeter() methods to Circle and Square
// (use math.Pi). Then uncomment these compile-time checks:
//
// var _ Shape = Circle{}
// var _ Shape = Square{}

// TotalArea sums the area of all shapes.
func TotalArea(shapes []Shape) float64 {
	// TODO
	return 0
}

// LargestFirst returns a NEW slice of shapes sorted by area, descending.
// Hint: slices.Clone + slices.SortFunc + cmp.Compare.
func LargestFirst(shapes []Shape) []Shape {
	// TODO
	return nil
}

// Celsius should implement fmt.Stringer so fmt.Print shows "21.5°C".
type Celsius float64

// TODO: add a String() string method to Celsius using fmt.Sprintf("%.1f°C", ...).

// CountingWriter wraps another io.Writer and counts bytes written through it.
// This "wrap an interface" pattern is everywhere in Go (gzip, bufio, hashing...).
type CountingWriter struct {
	W     io.Writer
	Count int64
}

// Write makes *CountingWriter an io.Writer.
func (c *CountingWriter) Write(p []byte) (int, error) {
	// TODO: forward to c.W, add the number of bytes actually written to Count.
	return 0, nil
}
