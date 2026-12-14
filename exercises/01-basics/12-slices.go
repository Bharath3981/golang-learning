//go:build ignore

// Example 12: arrays (fixed size) and slices (growable lists).
// Run: go run ./exercises/01-basics/12-slices.go
package main

import "fmt"

func main() {
	arr := [3]int{10, 20, 30} // array: always exactly 3 items
	fmt.Println(arr, len(arr))

	nums := []int{1, 2, 3} // slice: no size in the brackets
	nums = append(nums, 4) // append returns the new slice, so keep it
	fmt.Println(nums, len(nums))

	fmt.Println(nums[0])   // first item; positions start at 0
	fmt.Println(nums[1:3]) // positions 1 and 2 (3 is not included)

	for i, v := range nums {
		fmt.Println("position", i, "value", v)
	}

	// A sub-slice SHARES memory with the original.
	part := nums[:2]
	part[0] = 99
	fmt.Println(nums) // nums[0] changed too
}

// Try this:
//   1. Find the largest number in nums with a loop.
//   2. Print nums[10] and read the "panic" message.
