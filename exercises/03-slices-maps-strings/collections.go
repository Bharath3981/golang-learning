// Package collections covers Week 3: slices, maps, strings, runes.
package collections

// WordCount returns how many times each whitespace-separated word appears.
// Words are compared case-insensitively ("Go" and "go" are the same word,
// stored lowercase). Hint: strings.Fields, strings.ToLower.
func WordCount(s string) map[string]int {
	// TODO
	return nil
}

// Dedupe returns the unique values of in, keeping first-seen order.
// Hint: map[int]struct{} or map[int]bool as a set.
func Dedupe(in []int) []int {
	// TODO
	return nil
}

// Chunk splits in into consecutive slices of at most size elements.
// Chunk([]int{1,2,3,4,5}, 2) == [[1 2] [3 4] [5]]. size <= 0 returns nil.
func Chunk(in []int, size int) [][]int {
	// TODO
	return nil
}

// AppendSafe returns base with v appended, WITHOUT ever writing into
// base's backing array (even when base has spare capacity).
// This is the classic slice-aliasing trap: two appends to the same base
// can clobber each other when cap > len.
func AppendSafe(base []int, v int) []int {
	// TODO
	return nil
}

// Reverse reverses a string by runes, not bytes, so "héllo, 世界" works.
func Reverse(s string) string {
	// TODO
	return ""
}

// RuneCount returns the number of characters (runes) in s — which is not
// len(s) for non-ASCII text. Try not to use utf8.RuneCountInString.
func RuneCount(s string) int {
	// TODO
	return 0
}
