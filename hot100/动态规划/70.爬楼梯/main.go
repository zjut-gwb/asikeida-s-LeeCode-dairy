package main

func climbStairs(n int) int {
	if n == 1 {
		return 1
	}
	a, b := 1, 2
	for i := 3; i <= n; i++ {
		c := a + b
		a = b
		b = c
	}
	return b
}
