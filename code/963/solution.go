package main

import (
	"fmt"
)

const base int64 = 1 << 46
const unit = 2048

func solve(n int) int64 {
	table := make([]int64, n+1)
	freq, pairs := map[int64]int64{}, map[int64]int64{}
	for i := 1; i <= n; i++ {
		q, r := i/3, i%3
		key := table[q]
		f := key / base
		switch {
		case r == 1:
			key += unit * base
		case r == 2:
			key ^= 1
		case f >= 2*unit:
			key -= unit * base
		case f > 0:
			key -= f / 2 * base
		default:
			key &= 1
			bit := 1
			for ; q > 0; q /= 3 {
				if q%3 == 2 {
					key += 1 << bit
				} else {
					bit += 5
				}
			}
		}
		table[i] = key
		freq[key]++
	}
	for a, x := range freq {
		pairs[2*(a&^1)] += x * (x + 1) / 2
		for b, y := range freq {
			if b < a {
				pairs[a+b-2*(a&b&1)] += x * y
			}
		}
	}
	var answer int64
	for _, count := range pairs {
		answer += count * count
	}
	return answer
}

func main() {
	fmt.Println(solve(100000))
}
