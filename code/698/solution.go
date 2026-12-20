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
	for length := 1; ; length++ {
		w := length + 1
		allowed := make([]bool, w)
		for i := range allowed {
			allowed[i] = valid(i)
		}
		dp := make([]int64, w*w*w)
		for a := length; a >= 0; a-- {
			for b := length - a; b >= 0; b-- {
				for c := length - a - b; c >= 0; c-- {
					i := (a*w+b)*w + c
					if a+b+c == length {
						if allowed[a] && allowed[b] && allowed[c] {
							dp[i] = 1
						}
					} else {
						dp[i] = min(rank, dp[i+w*w]+dp[i+w]+dp[i+1])
					}
				}
			}
		}
		if rank > dp[0] {
			rank -= dp[0]
			continue
		}
		prefix := 0
		var ans int64
		for i := 0; i < length; i++ {
			for d, step := range []int{w * w, w, 1} {
				size := dp[prefix+step]
				if rank <= size {
					prefix += step
					ans = (10*ans + int64(d) + 1) % mod
					break
				}
				rank -= size
			}
		}
		return ans
	}
}
func main() { fmt.Println(solve(111111111111222333)) }
