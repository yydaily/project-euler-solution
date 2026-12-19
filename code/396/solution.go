package main

import "fmt"

const mod = 1_000_000_000

func advance(t int64, large bool) int64 {
	exponent := t
	if large {
		exponent += mod
	}
	factor := int64(2)
	for ; exponent > 0; exponent >>= 1 {
		if exponent&1 != 0 {
			t = t * factor % mod
		}
		factor = factor * factor % mod
	}
	return t
}

func length(n int64) int64 {
	t := 3 + (n & 1)
	if n&2 != 0 {
		t *= 2
	}
	if n&4 != 0 {
		t = advance(t, false)
	}
	if n&8 != 0 {
		rounds := t
		for i := int64(0); i < rounds; i++ {
			next := advance(t, i > 0)
			if i > 0 && next == t {
				break
			}
			t = next
		}
	}
	return (t + mod - 3) % mod
}

func main() {
	var total int64
	for n := int64(1); n < 16; n++ {
		total += length(n)
	}
	fmt.Println(total % mod)
}
