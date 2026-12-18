package main

import "fmt"

const mod = 100000000

func guest(f, r int64) int64 {
	a := f / 2
	first, root := 2*(a%mod)*((f-a)%mod)%mod, (2*a+1)%mod
	if f == 1 {
		first, root = 1, 2
	}
	pairs := ((r - 1) / 2) % mod
	odd := (first + pairs*(2*root+2*pairs-1)) % mod
	if r%2 == 1 {
		return odd
	}
	next := (root + 2*pairs) % mod
	return (next*next + mod - odd) % mod
}
func main() {
	const target = 71328803586048
	var total int64
	for two := int64(1); two <= 1<<27; two *= 2 {
		f := two
		for b := 0; b <= 12; b++ {
			total += guest(f, target/f)
			f *= 3
		}
	}
	fmt.Println(total % mod)
}
