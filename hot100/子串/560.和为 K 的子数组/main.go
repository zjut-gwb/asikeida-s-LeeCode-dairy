package leetcode

// @leet start
func subarraySum(nums []int, k int) int {
	s := make([]int, len(nums)+1)
	for i, value := range nums {
		s[i+1] = s[i] + value
	}
	ans := 0
	cnt := make(map[int]int, len(s))
	for _, sj := range s {
		ans += cnt[sj-k]
		cnt[sj]++
	}
	return ans
}

// @leet end
