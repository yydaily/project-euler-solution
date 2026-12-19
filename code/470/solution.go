package main

import (
	"fmt"
	"math"
)

func solve(n int) int64 {
	sums := make([][]int64, n+1)
	for k := range sums {
		sums[k] = make([]int64, n+1)
	}
	faces := make([]int64, n)
	total := 0.0
	for d := 1; d <= n; d++ {
		// Add only subsets whose largest visible face is d.
		for mask := 1 << (d - 1); mask < 1<<d; mask++ {
			k := 0
			for x := 1; x <= d; x++ {
				if mask&(1<<(x-1)) != 0 {
					faces[k] = int64(x)
					k++
				}
			}
			sums[k][0] += int64(d)
			var num, den int64 = 0, 1
			for t := 1; t <= n; t++ {
				var gain int64
				for i := k - 1; i >= 0 && faces[i]*den > num; i-- {
					gain += faces[i]*den - num
				}
				den *= int64(k)
				m := gain / den
				if m == 0 {
					break
				}
				// Sum the marginal profits over all positive integer costs.
				sums[k][t] += m*gain - m*(m+1)/2*den
				num = int64(k)*num + gain
			}
		}
		if d < 4 {
			continue
		}
		visits := 0.0
		choose := 1
		for k := 1; k <= d; k++ {
			visits += 1 / float64(choose)
			rewards := 0.0
			for t := n; t >= 0; t-- {
				rewards = rewards/float64(k) + float64(sums[k][t])
			}
			total += visits * rewards
			choose = choose * (d - k) / k
		}
	}
	return int64(math.Round(total))
}

func main() { fmt.Println(solve(20)) }
