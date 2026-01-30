package main

/*
================================================================================
QUESTION: Next Greater Element I
================================================================================
Source: https://www.geeksforgeeks.org/dsa/next-greater-element/
Difficulty:  Medium

PROBLEM:
Given an array arr[] of integers, determine the Next Greater Element (NGE) for every element in the array, maintaining the order of appearance.

The Next Greater Element for an element x is defined as the first element to the right of x in the array that is strictly greater than x.
If no such element exists for an element, its Next Greater Element is -1.

EXAMPLE:
Input: s = [1, 3, 2, 4]
Output: [3, 4, 4, -1]

================================================================================
NOTES:
================================================================================
Approach:
- Step 1
- Step 2

Time: O(n)
Space: O(1)

================================================================================
*/

import "fmt"

// ============================================================================
// SOLUTION
// ============================================================================

func solution(nums []int) int {
	// TODO: Implement
	return 0
}

// ============================================================================
// MAIN
// ============================================================================

func main() {
	// Test your solution
	fmt.Println(solution([]int{1, 2, 3}))
	fmt.Println(solution([]int{0}))
	fmt.Println(solution([]int{-1, 1}))
}
