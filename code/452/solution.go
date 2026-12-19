package main

import "fmt"

const limit, root, mod = 1000000000, 31622, 1234567891

var small, large [root + 1]int
var primes []int
var weight [30]int64

func count(x, first int) int64 {
	var pi int
	if x <= root {
		pi = small[x]
	} else {
		pi = large[limit/x]
	}
	total := int64(pi-first) * limit % mod
	for j := first; j < len(primes); j++ {
		p := primes[j]
		if p*p > x {
			break
		}
		for y, e := x/p, 1; y >= p; y, e = y/p, e+1 {
			total += weight[e]*count(y, j+1)%mod + weight[e+1]
		}
	}
	return total % mod
}

func main() {
	for i := 1; i <= root; i++ {
		small[i] = i - 1
		large[i] = limit/i - 1
	}
	for p := 2; p <= root; p++ {
		if small[p] == small[p-1] {
			continue
		}
		end := limit / (p * p)
		for i := 1; i <= root && i <= end; i++ {
			j := i * p
			if j <= root {
				large[i] -= large[j] - len(primes)
			} else {
				large[i] -= small[limit/j] - len(primes)
			}
		}
		for i := root; i >= p*p; i-- {
			small[i] -= small[i/p] - len(primes)
		}
		primes = append(primes, p)
	}
	var inverse [30]int64
	inverse[1], weight[0] = 1, 1
	for e := int64(1); e < 30; e++ {
		if e > 1 {
			inverse[e] = mod - mod/e*inverse[mod%e]%mod
		}
		weight[e] = weight[e-1] * (limit + e - 1) % mod * inverse[e] % mod
	}
	fmt.Println((count(limit, 0) + 1) % mod)
}
