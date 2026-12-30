package main

import (
	"fmt"
	"math"
	"sort"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func solve(n int) int {
	m, upper := n/4, 0
	for i := 1; i <= m; i++ {
		upper += 2 * (2*i - 1) * i
	}
	bound := int(math.Sqrt(float64(upper / 2)))
	type vector struct{ x, y int }
	var vectors []vector
	for x := 1; x <= m && x*(x+1)/2 <= bound; x++ {
		count := 0
		for y := 1; y <= m; y++ {
			for j := 1; j <= x; j++ {
				if gcd(j, y) == 1 {
					count++
				}
			}
			if count > m {
				break
			}
			if gcd(x, y) == 1 {
				vectors = append(vectors, vector{x, y})
			}
		}
	}
	sort.Slice(vectors, func(i, j int) bool { a, b := vectors[i], vectors[j]; return a.y*b.x < b.y*a.x })
	for axis := 0; axis <= 1; axis++ {
		k := m - axis
		dp := make([][]int, k+1)
		for i := range dp {
			dp[i] = make([]int, bound+1)
			for j := range dp[i] {
				dp[i][j] = upper
			}
		}
		dp[0][0] = axis
		// minWidth uses the processed prefix. minHeight uses the suffix.
		minWidth, minHeight, freq := make([]int, k+1), make([]int, k+1), make([]int, m+1)
		for j := 1; j <= k; j++ {
			minWidth[j] = bound + 1
		}
		for _, v := range vectors {
			freq[v.y]++
		}
		for idx, v := range vectors {
			x, y := v.x, v.y
			freq[y]--
			available := 0
			for h := 1; h <= m && available < k; h++ {
				for i := 0; i < freq[h] && available < k; i++ {
					available++
					minHeight[available] = minHeight[available-1] + h
				}
			}
			for j := min(k, idx+1); j >= max(1, k-available); j-- {
				low := minWidth[j-1] + x
				minWidth[j] = min(minWidth[j], low)
				r := k - j
				high := bound - r
				if r > 0 {
					high = min(high, (upper/(2*minHeight[r])-r)/2)
				}
				for w := low; w <= high; w++ {
					cost := dp[j-1][w-x] + 2*((2*w-x+axis)*y+axis*x)
					if cost < dp[j][w] {
						dp[j][w] = cost
					}
				}
			}
		}
		for _, value := range dp[k] {
			upper = min(upper, value)
		}
	}
	return upper
}
func main() { fmt.Println(solve(1000)) }
