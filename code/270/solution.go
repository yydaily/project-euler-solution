package main

import "fmt"

func solve(n int) int64 {
	size := 4 * n
	x, y := make([]int, size), make([]int, size)
	for i := 0; i < n; i++ {
		x[i] = i
		x[n+i], y[n+i] = n, i
		x[2*n+i], y[2*n+i] = n-i, n
		y[3*n+i] = n - i
	}
	dp := make([][]int64, size)
	for i := range dp {
		dp[i] = make([]int64, size)
		if i+1 < size {
			dp[i][i+1] = 1
		}
	}
	for gap := 2; gap < size; gap++ {
		for i := 0; i+gap < size; i++ {
			j := i + gap
			for k := i + 1; k < j; k++ {
				// Exclude degenerate triangles on one side of the square.
				if (x[k]-x[i])*(y[j]-y[i]) != (y[k]-y[i])*(x[j]-x[i]) {
					dp[i][j] += dp[i][k] * dp[k][j]
				}
			}
			dp[i][j] %= 100000000
		}
	}
	return dp[0][size-1]
}

func main() { fmt.Println(solve(30)) }
