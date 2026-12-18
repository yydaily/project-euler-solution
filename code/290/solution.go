package main

import "fmt"

func digitSum(value int) int {
	sum := 0
	for value > 0 {
		sum += value % 10
		value /= 10
	}
	return sum
}

func main() {
	const length = 18
	const offset = 9 * length
	type table [137][2*offset + 1]int64
	dp := new(table)
	dp[0][offset] = 1
	for i := 0; i < length; i++ {
		next := new(table)
		for carry := 0; carry < 137; carry++ {
			for d := 0; d < 10; d++ {
				value := 137*d + carry
				delta := d - value%10
				for j := offset - 9*i; j <= offset+9*i; j++ {
					next[value/10][j+delta] += dp[carry][j]
				}
			}
		}
		dp = next
	}
	var total int64
	for carry := 0; carry < 137; carry++ {
		total += dp[carry][offset+digitSum(carry)]
	}
	fmt.Println(total)
}
