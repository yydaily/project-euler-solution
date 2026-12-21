package main

import (
	"fmt"
)

const mod = 1000000007

var memo [26][26][51][52]int
var dist [26][26][226]int
var choose [26][26]int

func countWays(a, b, carry, budget int) int {
	if a < b {
		return countWays(b, a, -carry, budget)
	}
	if a == 0 {
		if carry == 0 {
			return 1
		}
		return 0
	}
	if known := memo[a][b][carry+25][budget]; known != 0 {
		return known - 1
	}
	t, left := a+b, budget-a-b
	total := 0
	for i := 0; i <= a && i <= left; i++ {
		for j := 0; j <= b && i+j <= left; j++ {
			shift := carry + a - i - 9*b
			value := 0
			for r := (10 - shift%10) % 10; r <= 8*t+i+j; r += 10 {
				sub := countWays(i, j, (r+shift)/10, left)
				value = (value + dist[t][i+j][r]*sub) % mod
			}
			total = (total + choose[a][i]*choose[b][j]%mod*value) % mod
		}
	}
	memo[a][b][carry+25][budget] = total + 1
	return total
}

func solve(n int) int {
	dist[0][0][0] = 1
	choose[0][0] = 1
	for t := 1; t <= (n+1)/2; t++ {
		choose[t][0] = 1
		for c := 1; c <= t; c++ {
			choose[t][c] = choose[t-1][c-1] + choose[t-1][c]
		}
		for c := 0; c <= t; c++ {
			p, width := 0, 9
			if c > 0 {
				p, width = c-1, 10
			}
			for r := 0; r <= 8*(t-1)+p; r++ {
				for d := 0; d < width; d++ {
					dist[t][c][r+d] = (dist[t][c][r+d] + dist[t-1][p][r]) % mod
				}
			}
		}
	}
	total := 0
	for k := 2; k <= (n+1)/2; k++ {
		for a := 1; a < k; a++ {
			total += countWays(a, k-a, 0, n+1-k)
		}
	}
	return total % mod
}

func main() {
	fmt.Println(solve(50))
}
