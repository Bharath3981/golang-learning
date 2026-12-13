package interfaces

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"testing"
)

const eps = 1e-9

func shape(t *testing.T, v any) Shape {
	t.Helper()
	s, ok := v.(Shape) // type assertion: does v satisfy Shape?
	if !ok {
		t.Fatalf("%T does not implement Shape yet", v)
	}
	return s
}

func TestShapes(t *testing.T) {
	c := shape(t, Circle{Radius: 1})
	s := shape(t, Square{Side: 2})
	if math.Abs(c.Area()-math.Pi) > eps || math.Abs(c.Perimeter()-2*math.Pi) > eps {
		t.Errorf("Circle area/perimeter wrong: %v %v", c.Area(), c.Perimeter())
	}
	if s.Area() != 4 || s.Perimeter() != 8 {
		t.Errorf("Square area/perimeter wrong: %v %v", s.Area(), s.Perimeter())
	}
	if got := TotalArea([]Shape{c, s}); math.Abs(got-(math.Pi+4)) > eps {
		t.Errorf("TotalArea = %v, want %v", got, math.Pi+4)
	}

	small := shape(t, Square{Side: 1})
	in := []Shape{small, s, c}
	got := LargestFirst(in)
	if len(got) != 3 || got[0] != s || got[1] != c || got[2] != small {
		t.Errorf("LargestFirst = %v", got)
	}
	if in[0] != small {
		t.Error("LargestFirst modified its input")
	}
}

func TestCelsiusStringer(t *testing.T) {
	var v any = Celsius(21.5)
	if _, ok := v.(fmt.Stringer); !ok {
		t.Fatal("Celsius does not implement fmt.Stringer yet")
	}
	if got := fmt.Sprint(Celsius(21.5)); got != "21.5°C" {
		t.Errorf("Sprint = %q, want 21.5°C", got)
	}
}

func TestCountingWriter(t *testing.T) {
	var buf bytes.Buffer
	cw := &CountingWriter{W: &buf}
	var w io.Writer = cw
	fmt.Fprintf(w, "hello %s", "world")
	io.WriteString(w, "!")
	if buf.String() != "hello world!" {
		t.Errorf("underlying writer got %q", buf.String())
	}
	if cw.Count != 12 {
		t.Errorf("Count = %d, want 12", cw.Count)
	}
}
