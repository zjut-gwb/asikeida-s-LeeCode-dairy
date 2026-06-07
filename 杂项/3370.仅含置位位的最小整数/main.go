package leetcode

import "math/bits"

// @leet start
func smallestNumber(n int) int {
	return 1<<bits.Len(uint(n)) - 1
}

// @leet end
