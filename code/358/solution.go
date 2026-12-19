package main

import "fmt"

func power10(e, mod int64) int64 {
	base, result := int64(10), int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			result = result * base % mod
		}
		base = base * base % mod
	}
	return result
}
func fullPeriod(p int64) bool {
	for d := int64(2); d*d <= p; d++ {
		if p%d == 0 {
			return false
		}
	}
	t := p - 1
	for q := int64(2); q*q <= t; q++ {
		if t%q != 0 {
			continue
		}
		if power10((p-1)/q, p) == 1 {
			return false
		}
		for t%q == 0 {
			t /= q
		}
	}
	return t == 1 || power10((p-1)/t, p) != 1
}
func main() {
	const low, high = 100000000000/138 + 1, 100000000000 / 137
	// 56789 * 9891 = -1 (mod 100000).
	first := int64(low + (100000+9891-low%100000)%100000)
	for p := first; p <= high; p += 100000 {
		if fullPeriod(p) {
			fmt.Println(9 * (p - 1) / 2)
			return
		}
	}
	panic("missing cyclic number")
}
