package main

import (
	"fmt"
)

func solve(n int) int64 {
	var table [51][51][51]int64
	var branch [51][51]int64
	var count [51]int64
	for d := 1; d < n; d++ {
		table[d][0][0] = 1
	}
	var answer int64
	for size := 1; size <= n; size++ {
		var rooted, oriented int64
		for d := 1; d < n; d++ {
			rooted += table[d][size-1][d]
			branch[size][d] = table[d][size-1][d-1]
			count[size] += branch[size][d]
		}
		for a := 1; a < size; a++ {
			b := size - a
			for d := 1; d < n; d++ {
				oriented += branch[a][d] * (count[b] - branch[b][d])
			}
		}
		if size >= 3 {
			answer += rooted - oriented/2
		}
		for d := 1; d < n; d++ {
			types := count[size] - branch[size][d]
			if types == 0 {
				continue
			}
			for s := n - size - 1; s >= 0; s-- {
				for j := 0; j <= s && j < d; j++ {
					old := table[d][s][j]
					if old == 0 {
						continue
					}
					ways := int64(1)
					for k := 1; j+k <= d && s+k*size < n; k++ {
						ways = ways * (types + int64(k) - 1) / int64(k)
						table[d][s+k*size][j+k] += old * ways
					}
				}
			}
		}
	}
	return answer
}

func main() {
	fmt.Println(solve(50))
}
