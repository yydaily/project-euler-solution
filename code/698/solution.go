package main

import (
	"fmt"
)

const mod int64 = 123123123

func valid(n int) bool {
	if n == 1 {
		return true
	}
	var freq [3]int
	for ; n > 0; n /= 10 {
		d := n % 10
		if d < 1 || d > 3 {
			return false
		}
		freq[d-1]++
	}
	for _, f := range freq {
		if f > 0 && !valid(f) {
			return false
		}
	}
	return true
}
func solve(rank int64) int64 {
	allowed := []bool{true}
	choose := [][]int64{{1}}
	var used [3]int
	for length := 1; ; length++ {
		allowed = append(allowed, valid(length))
		row := make([]int64, length+1)
		row[0], row[length] = 1, 1
		for i := 1; i < length; i++ {
			row[i] = choose[length-1][i-1] + choose[length-1][i]
		}
		choose = append(choose, row)
		count := func() int64 {
			n := length - used[0] - used[1] - used[2]
			var total int64
			for i := 0; i <= n; i++ {
				if !allowed[used[0]+i] {
					continue
				}
				for j := 0; j <= n-i; j++ {
					if !allowed[used[1]+j] || !allowed[used[2]+n-i-j] {
						continue
					}
					a, b := choose[n][i], choose[n-i][j]
					if a > (rank-total-1)/b {
						return rank
					}
					total += a * b
				}
			}
			return total
		}
		size := count()
		if rank > size {
			rank -= size
			continue
		}
		var ans int64
		for pos := 0; pos < length; pos++ {
			for d := 0; d < 3; d++ {
				used[d]++
				size = count()
				if rank <= size {
					ans = (10*ans + int64(d) + 1) % mod
					break
				}
				rank -= size
				used[d]--
			}
		}
		return ans
	}
}
func main() { fmt.Println(solve(111111111111222333)) }
