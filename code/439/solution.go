package main

import (
	"fmt"
	"math"
)

const mod = 1000000000

func triangle(x int64) int64 {
	x %= 2 * mod
	return x * (x + 1) / 2 % mod
}

func main() {
	const n, limit = 100000000000, 2000000
	small := make([]int64, limit+1)
	for i := 1; i <= limit; i++ {
		for j := i; j <= limit; j += i {
			small[j] += int64(i)
		}
	}
	var t, previous int64
	for j := 1; j <= limit; j++ {
		t = (t + small[j]) % mod
		square := t * t % mod
		small[j] = (square - previous + mod) % mod
		previous = square
	}
	composite := make([]bool, limit+1)
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		for k := limit / p; k > 0; k-- {
			if k > 1 {
				composite[p*k] = true
			}
			small[p*k] = (small[p*k] + mod - int64(p)*small[k]%mod) % mod
		}
	}
	for j := 1; j <= limit; j++ {
		small[j] = (small[j] + small[j-1]) % mod
	}
	const last = n / (limit + 1)
	large := make([]int64, last+1)
	for i := int64(last); i > 0; i-- {
		x := n / i
		root := int64(math.Sqrt(float64(x)))
		tailBase := triangle(root)
		subtract := int64(0)
		t = 0
		for d := int64(1); d <= root; d++ {
			q := x / d
			tail := triangle(q) - tailBase
			t += d*q + tail
			subtract += tail * (small[d] - small[d-1]) % mod
			if d > 1 {
				var sub int64
				if q <= limit {
					sub = small[q]
				} else {
					sub = large[n/q]
				}
				subtract += d * sub % mod
			}
		}
		t %= mod
		large[i] = ((t*t-subtract)%mod + mod) % mod
	}
	fmt.Println(large[1])
}
