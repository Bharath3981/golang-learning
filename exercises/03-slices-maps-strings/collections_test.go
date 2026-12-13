package collections

import (
	"maps"
	"slices"
	"testing"
)

func TestWordCount(t *testing.T) {
	got := WordCount("Go is fun and go is fast")
	want := map[string]int{"go": 2, "is": 2, "fun": 1, "and": 1, "fast": 1}
	if !maps.Equal(got, want) {
		t.Errorf("WordCount = %v, want %v", got, want)
	}
}

func TestDedupe(t *testing.T) {
	if got, want := Dedupe([]int{3, 1, 3, 2, 1, 4}), []int{3, 1, 2, 4}; !slices.Equal(got, want) {
		t.Errorf("Dedupe = %v, want %v", got, want)
	}
}

func TestChunk(t *testing.T) {
	got := Chunk([]int{1, 2, 3, 4, 5}, 2)
	want := [][]int{{1, 2}, {3, 4}, {5}}
	if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Errorf("Chunk = %v, want %v", got, want)
	}
	if got := Chunk([]int{1}, 0); got != nil {
		t.Errorf("Chunk(size 0) = %v, want nil", got)
	}
}

func TestAppendSafe(t *testing.T) {
	base := make([]int, 3, 10) // spare capacity: plain append would share memory
	a := AppendSafe(base, 1)
	b := AppendSafe(base, 2)
	if len(a) != 4 || a[3] != 1 {
		t.Errorf("a = %v, want [0 0 0 1] (was it overwritten by the second append?)", a)
	}
	if len(b) != 4 || b[3] != 2 {
		t.Errorf("b = %v, want [0 0 0 2]", b)
	}
	if len(base) != 3 {
		t.Errorf("base length changed to %d", len(base))
	}
}

func TestReverse(t *testing.T) {
	for in, want := range map[string]string{"": "", "abc": "cba", "héllo, 世界": "界世 ,olléh"} {
		if got := Reverse(in); got != want {
			t.Errorf("Reverse(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRuneCount(t *testing.T) {
	if got := RuneCount("héllo, 世界"); got != 9 {
		t.Errorf("RuneCount = %d, want 9 (len in bytes is %d)", got, len("héllo, 世界"))
	}
}
