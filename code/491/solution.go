package main

import "fmt"

func main() {
	// Temporarily distinguish the two copies of each digit.
	var dp [11][11]int64
	dp[0][0] = 1
	for i := 0; i < 20; i++ {
		for k := 10; k > 0; k-- {
			for r, count := range dp[k-1] {
				dp[k][(r+i%10)%11] += count
			}
		}
	}
	fact := int64(1)
	for i := int64(2); i <= 10; i++ {
		fact *= i
	}
	// Complementary selections have the same weight. One tenth start with 0.
	fmt.Println(dp[10][45%11] * fact * fact / (1 << 10) * 9 / 10)
}
