package main

import (
	"fmt"
	"math/bits"
)

var memo = make(map[[2]int]string)

// Byte values encode ranks, preserving lexicographic order.
func first(n, moves int) string {
	if n == 1 {
		return string([]byte{1})
	}
	key := [2]int{n, moves}
	if s, ok := memo[key]; ok {
		return s
	}
	best := ""
	for r := 1; r <= n; r++ {
		left := moves
		if r < n {
			left -= 1 << (r - 1)
		}
		if left < 0 || left >= 1<<(n-2) {
			continue
		}
		word := []byte(first(n-1, left))
		for i, x := range word {
			if int(x) >= r {
				word[i]++
			}
		}
		s := string(append(word, byte(r)))
		if best == "" || s < best {
			best = s
		}
	}
	memo[key] = best
	return best
}
func solve(k int64) int64 {
	for k%2 == 0 {
		k /= 2
	}
	n := bits.Len64(uint64(k)) + 1
	perm := first(n, int(k))
	var rank int64
	for i := 0; i < n; i++ {
		rank *= int64(n - i)
		for j := i + 1; j < n; j++ {
			if perm[j] < perm[i] {
				rank++
			}
		}
	}
	return rank + 1
}
func main() {
	k := int64(1)
	for i := 0; i < 12; i++ {
		k *= 12
	}
	fmt.Println(solve(k))
}
