package leetcode

// @leet start
func leftRightDifference(nums []int) []int {
	total := 0
	for _, value := range nums {
		total += value
	}
	ans := make([]int, len(nums))
	leftSum := 0
	for i, value := range nums {
		ans[i] = abs(2*leftSum + value - total)
		leftSum += value
	}
	return ans
}

func abs(x int) int {
	if x >= 0 {
		return x
	} else {
		return -x
	}
}

// @leet end
