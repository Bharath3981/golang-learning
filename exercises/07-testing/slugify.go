// Package slugify is the subject of Week 5's testing exercise.
//
// Unlike the other folders, the code here is already written and YOU write
// the tests. There is at least one bug hiding in Slugify. Find it with
// table-driven tests and fuzzing, then fix it.
package slugify

import (
	"strings"
	"unicode"
)

// Slugify turns a title into a URL slug:
//   - lowercase
//   - letters and digits are kept
//   - every run of other characters becomes a single "-"
//   - no leading or trailing "-"
//
// Example: "Hello, World!" -> "hello-world"
func Slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			dash = false
			continue
		}
		if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return b.String()
}
