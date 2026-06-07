package leetcode

// @leet start
func leftRightDifference(nums []int) []int {
	n := len(nums)
	if n == 1 {
		return []int{0}
	}
	leftSum, rightSum := make([]int, n), make([]int, n)
	leftSum[0], rightSum[n-1] = 0, 0

	for i, j := 1, n-2; i < n; i, j = i+1, j-1 {
		leftSum[i] = leftSum[i-1] + nums[i-1]
		rightSum[j] = rightSum[j+1] + nums[j+1]
	}
	ans := make([]int, n)
	for i := range leftSum {
		ans[i] = abs(leftSum[i], rightSum[i])
	}
	return ans
}

func abs(x, y int) int {
	if x >= y {
		return x - y
	} else {
		return y - x
	}
}

// @leet end
