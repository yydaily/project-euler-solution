package main

import "fmt"

const size = 250
const base int64 = 100_000_000
const mod = base * base

type counts [size]int64

func residue(n int) int {
	value, power := 1, n%size
	for e := n; e > 0; e >>= 1 {
		if e&1 != 0 {
			value = value * power % size
		}
		power = power * power % size
	}
	return value
}

// Split each coefficient into two 8-digit parts to avoid overflow.
func product(x, y int64) int64 {
	low := (x % base) * (y % base)
	cross := (x/base)*(y%base) + (x%base)*(y/base)
	return (low + (cross%base)*base) % mod
}

func combine(a, b counts) counts {
	var result counts
	for i, x := range a {
		for j, y := range b {
			k := (i + j) % size
			result[k] = (result[k] + product(x, y)) % mod
		}
	}
	return result
}

func main() {
	// i^i mod 250 repeats every 500 terms. Keep the first 250 for the tail.
	block := counts{1}
	var result counts
	for i := 1; i <= 500; i++ {
		shift := residue(i)
		var next counts
		for j := range next {
			next[j] = (block[j] + block[(j+size-shift)%size]) % mod
		}
		block = next
		if i == 250 {
			result = block
		}
	}
	for repeats := 500; repeats > 0; repeats >>= 1 {
		if repeats&1 != 0 {
			result = combine(result, block)
		}
		if repeats > 1 {
			block = combine(block, block)
		}
	}
	fmt.Printf("%016d\n", (result[0]+mod-1)%mod)
}
