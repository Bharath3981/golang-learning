package generics

import (
	"slices"
	"strconv"
	"testing"
)

func TestMapFilterReduce(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5}
	if got := Map(nums, strconv.Itoa); !slices.Equal(got, []string{"1", "2", "3", "4", "5"}) {
		t.Errorf("Map = %v", got)
	}
	if got := Filter(nums, func(n int) bool { return n%2 == 1 }); !slices.Equal(got, []int{1, 3, 5}) {
		t.Errorf("Filter = %v", got)
	}
	sum := Reduce(nums, 0, func(acc, n int) int { return acc + n })
	if sum != 15 {
		t.Errorf("Reduce sum = %d, want 15", sum)
	}
	joined := Reduce(nums, "", func(acc string, n int) string { return acc + strconv.Itoa(n) })
	if joined != "12345" {
		t.Errorf("Reduce join = %q", joined)
	}
}

func TestMax(t *testing.T) {
	if m, ok := Max([]int{3, 9, 2}); !ok || m != 9 {
		t.Errorf("Max ints = %v, %v", m, ok)
	}
	if m, ok := Max([]string{"pear", "apple", "zoo"}); !ok || m != "zoo" {
		t.Errorf("Max strings = %v, %v", m, ok)
	}
	if _, ok := Max([]float64{}); ok {
		t.Error("Max(empty) ok = true")
	}
}

func TestStack(t *testing.T) {
	var s Stack[string]
	if _, ok := s.Pop(); ok {
		t.Error("Pop on empty stack ok = true")
	}
	s.Push("a")
	s.Push("b")
	if s.Len() != 2 {
		t.Errorf("Len = %d, want 2", s.Len())
	}
	if v, ok := s.Pop(); !ok || v != "b" {
		t.Errorf("Pop = %q, %v, want b", v, ok)
	}
	if v, _ := s.Pop(); v != "a" {
		t.Errorf("Pop = %q, want a", v)
	}
}

func TestSet(t *testing.T) {
	a := NewSet(1, 2, 3, 4)
	b := NewSet(3, 4, 5)
	if !a.Has(1) || a.Has(5) {
		t.Error("Has is wrong")
	}
	got := a.Intersect(b)
	if len(got) != 2 || !got.Has(3) || !got.Has(4) {
		t.Errorf("Intersect = %v, want {3, 4}", got)
	}
}
