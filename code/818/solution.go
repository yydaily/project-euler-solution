package main

import (
	"fmt"
)

type line [2]uint64

func makeLine(a, b, c int) line {
	var v line
	for _, i := range []int{a, b, c} {
		v[i/64] |= 1 << (i % 64)
	}
	return v
}

func third(a, b int) int {
	c := 0
	for s := 1; s <= 27; s *= 3 {
		c += (3 - (a/s+b/s)%3) % 3 * s
	}
	return c
}

func choose(n, k int) int64 {
	result := int64(1)
	for i := 1; i <= k; i++ {
		result = result * int64(n-i+1) / int64(i)
	}
	return result
}

func solve(n int) int64 {
	var lines []line
	var completion [81][81]int
	for a := 0; a < 81; a++ {
		for b := a + 1; b < 81; b++ {
			c := third(a, b)
			completion[a][b] = c
			if c > b {
				lines = append(lines, makeLine(a, b, c))
			}
		}
	}
	// Equal, intersecting, parallel, skew.
	second := []line{makeLine(0, 1, 2), makeLine(0, 3, 6), makeLine(3, 4, 5), makeLine(9, 12, 15)}
	var freq [13]int64
	for t, weight := range []int64{1, 117, 26, 936} {
		lo, hi := second[0][0]|second[t][0], second[0][1]|second[t][1]
		for _, next := range lines {
			used := line{lo | next[0], hi | next[1]}
			var cards [9]int
			k, three := 0, 0
			for b := 0; b < 81; b++ {
				if used[b/64]&(1<<(b%64)) == 0 {
					continue
				}
				for _, a := range cards[:k] {
					c := completion[a][b]
					if c > b && used[c/64]&(1<<(c%64)) != 0 {
						three++
					}
				}
				cards[k] = b
				k++
			}
			two := k*(k-1)/2 - 3*three
			one := 40*k - 2*two - 3*three
			zero := len(lines) - one - two - three
			freq[k] += weight * int64(three)
			freq[k+1] += weight * int64(two)
			freq[k+2] += weight * int64(one)
			freq[k+3] += weight * int64(zero)
		}
	}
	var ans int64
	for k := 3; k <= 12 && k <= n; k++ {
		ans += freq[k] * choose(81-k, n-k)
	}
	return ans * 1080
}

func main() {
	fmt.Println(solve(12))
}
