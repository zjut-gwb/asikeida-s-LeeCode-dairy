package leetcode

// @leet start

func singleNumber(nums []int) int {
	ans := int32(0)
	for i := range 32 {
		cnt1 := int32(0)
		for _, x := range nums {
			cnt1 += int32(x) >> i & 1
		}
		ans |= cnt1 % 3 << i
	}
	return int(ans)
}

// @leet end
