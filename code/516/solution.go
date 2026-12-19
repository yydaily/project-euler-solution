package main

import (
	"fmt"
	"slices"
	"sort"
)

func prime(n int64) bool {
	if n%2 == 0 {
		return false
	}
	for d := int64(3); d*d <= n; d += 2 {
		if n%d == 0 {
			return false
		}
	}
	return true
}
func solve(limit int64) int64 {
	smooth := []int64{1}
	for _, p := range []int64{2, 3, 5} {
		for i := 0; i < len(smooth); i++ {
			if next := p * smooth[i]; next <= limit {
				smooth = append(smooth, next)
			}
		}
	}
	slices.Sort(smooth)
	prefix := make([]int64, len(smooth)+1)
	var primes []int64
	for i, h := range smooth {
		prefix[i+1] = prefix[i] + h
		if h >= 5 && h < limit && prime(h+1) {
			primes = append(primes, h+1)
		}
	}
	var visit func(int64, int) int64
	visit = func(base int64, start int) int64 {
		bound := limit / base
		count := sort.Search(len(smooth), func(i int) bool { return smooth[i] > bound })
		total := base * prefix[count]
		for i := start; i < len(primes) && primes[i] <= bound; i++ {
			total += visit(base*primes[i], i+1)
		}
		return total & 0xffffffff
	}
	return visit(1, 0)
}
func main() { fmt.Println(solve(1000000000000)) }
