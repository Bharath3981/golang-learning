package basics

import (
	"errors"
	"slices"
	"testing"
)

func TestSum(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want int
	}{
		{"empty", nil, 0},
		{"one", []int{5}, 5},
		{"many", []int{1, 2, 3, 4}, 10},
		{"negative", []int{-3, 3, -1}, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sum(tt.in...); got != tt.want {
				t.Errorf("Sum(%v) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestMinMax(t *testing.T) {
	if _, _, ok := MinMax(nil); ok {
		t.Error("MinMax(nil) ok = true, want false")
	}
	min, max, ok := MinMax([]int{3, -2, 9, 0})
	if !ok || min != -2 || max != 9 {
		t.Errorf("MinMax = (%d, %d, %v), want (-2, 9, true)", min, max, ok)
	}
	min, max, ok = MinMax([]int{7})
	if !ok || min != 7 || max != 7 {
		t.Errorf("MinMax single = (%d, %d, %v), want (7, 7, true)", min, max, ok)
	}
}

func TestDivide(t *testing.T) {
	q, r, err := Divide(17, 5)
	if err != nil || q != 3 || r != 2 {
		t.Errorf("Divide(17, 5) = (%d, %d, %v), want (3, 2, nil)", q, r, err)
	}
	if _, _, err := Divide(1, 0); !errors.Is(err, ErrDivideByZero) {
		t.Errorf("Divide(1, 0) err = %v, want ErrDivideByZero", err)
	}
}

func TestFizzBuzz(t *testing.T) {
	want := []string{"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz", "11", "Fizz", "13", "14", "FizzBuzz"}
	if got := FizzBuzz(15); !slices.Equal(got, want) {
		t.Errorf("FizzBuzz(15) = %v, want %v", got, want)
	}
	if got := FizzBuzz(0); len(got) != 0 {
		t.Errorf("FizzBuzz(0) = %v, want empty", got)
	}
}

func TestGrade(t *testing.T) {
	cases := map[int]string{100: "A", 90: "A", 89: "B", 80: "B", 75: "C", 60: "D", 59: "F", 0: "F", -1: "invalid", 101: "invalid"}
	for score, want := range cases {
		if got := Grade(score); got != want {
			t.Errorf("Grade(%d) = %q, want %q", score, got, want)
		}
	}
}

func TestDeferOrder(t *testing.T) {
	if got, want := DeferOrder(4), []int{3, 2, 1, 0}; !slices.Equal(got, want) {
		t.Errorf("DeferOrder(4) = %v, want %v", got, want)
	}
}
