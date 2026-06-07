package leetcode

// @leet start
func majorityElement(nums []int) int {
	var ans int
	hp := 0
	for _, x := range nums {
		if hp == 0 {
			ans, hp = x, 1
		} else if x == ans {
			hp++
		} else {
			hp--
		}
	}
	return ans
}

// @leet end
