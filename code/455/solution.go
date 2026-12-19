package main

import "fmt"

func power(a, e, mod int64) int64 {
	r := int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			r = r * a % mod
		}
		a = a * a % mod
	}
	return r
}

func main() {
	var seed [10000]int64
	for n := int64(0); n < 10000; n++ {
		x := int64(0)
		for {
			y := power(n, x+10000, 10000)
			if x == y {
				break
			}
			x = y
		}
		seed[n] = x
	}
	var sum int64
	for n := int64(2); n <= 1000000; n++ {
		if n%10 == 0 {
			continue
		}
		x := seed[n%10000]
		for m := int64(10000); m < 1000000000; m *= 10 {
			x = power(n, x+m, 10*m)
		}
		sum += x
	}
	fmt.Println(sum)
}
