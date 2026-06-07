package leetcode

// @leet start
func findAnagrams(s string, p string) []int {
	ans := []int{}
	cntp := [26]int{}
	for _, value := range p {
		cntp[value-'a']++
	}

	cnts := [26]int{}
	for right, value := range s {
		cnts[value-'a']++
		left := right - len(p) + 1
		if left < 0 {
			continue
		}
		if cnts == cntp {
			ans = append(ans, left)
		}
		cnts[s[left]-'a']--
	}
	return ans
}

// @leet end
