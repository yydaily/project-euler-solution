package main

import (
	"fmt"
	"math"
)

func offset(i int) int { return i * (i + 1) / 2 }
func solve(n, target int) int32 {
	type move struct{ dx, dy int }
	var moves []move
	var vertical []int
	for a, b := 1, 2; a*a <= 2*n*n; a, b = b, a+b {
		if a <= n {
			vertical = append(vertical, a)
		}
		for x := 1; x <= a && x <= n; x++ {
			y := int(math.Sqrt(float64(a*a - x*x)))
			if y <= n && x*x+y*y == a*a {
				moves = append(moves, move{x, y})
			}
		}
	}
	dp := make([]int32, offset(n+1))
	row := make([]int64, n+1)
	for i := 0; i <= n; i++ {
		clear(row[:i+1])
		if i == 0 {
			row[0] = 1
		}
		for _, m := range moves {
			dx, dy := m.dx, m.dy
			if dx > i || dy > i {
				continue
			}
			x := i - dx
			start := offset(x)
			end := min(i-dy, x)
			for y := 0; y <= end; y++ {
				row[y+dy] += int64(dp[start+y])
			}
			for y := end + 1; y <= i-dy && y < i; y++ {
				row[y+dy] += int64(dp[offset(y)+x])
			}
		}
		start := offset(i)
		for j := 0; j <= i; j++ {
			value := row[j]
			// The reflected horizontal step also uses this row on the diagonal.
			for _, step := range vertical {
				if step > j {
					break
				}
				value += int64(dp[start+j-step])
				if i == j {
					value += int64(dp[start+j-step])
				}
			}
			dp[start+j] = int32(value % 1000000007)
		}
	}
	return dp[offset(n)+target]
}
func main() { fmt.Println(solve(10000, 10000)) }
