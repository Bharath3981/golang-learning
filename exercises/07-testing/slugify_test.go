package slugify

import "testing"

// A starter test. It passes. Your job: turn it into a proper table-driven
// test with t.Run subtests, then add a benchmark, an example, and a fuzz
// test (see README.md). One of your cases should expose the bug.
func TestSlugify(t *testing.T) {
	if got := Slugify("Hello World"); got != "hello-world" {
		t.Errorf("Slugify = %q, want %q", got, "hello-world")
	}
}
