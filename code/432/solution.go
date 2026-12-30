package main

import "fmt"

func main() {
	const n, mod, k, limit = 100000000000, 1000000000, 510510, 5000000
	small := make([]int64, limit+1)
	prefix := make([]int64, k+1)
	composite := make([]bool, limit+1)
	for i := 1; i <= limit; i++ {
		small[i] = int64(i)
	}
	for i := 1; i <= k; i++ {
		prefix[i] = 1
	}
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		if p <= limit/p {
			for j := p * p; j <= limit; j += p {
				composite[j] = true
			}
		}
		if k%p == 0 {
			for j := p; j <= k; j += p {
				prefix[j] = 0
			}
		} else {
			for j := p; j <= limit; j += p {
				small[j] -= small[j] / int64(p)
			}
		}
	}
	for i := 1; i <= k; i++ {
		prefix[i] += prefix[i-1]
	}
	for i := 1; i <= limit; i++ {
		small[i] = (small[i] + small[i-1]) % mod
	}
	const last = n / (limit + 1)
	large := make([]int64, last+1)
	for i := int64(last); i >= 1; i-- {
		// Starting at i = 1, only coprime multipliers d lead to i*d.
		if prefix[i] == prefix[i-1] {
			continue
		}
		x := n / i
		value := x % (2 * mod) * ((x + 1) % (2 * mod)) / 2 % mod
		previous := int64(1)
		for d, end := int64(2), int64(0); d <= x; d = end + 1 {
			q := x / d
			end = x / q
			count := end/k*prefix[k] + prefix[end%k]
			if count == previous {
				continue
			}
			var sub int64
			if q <= limit {
				sub = small[q]
			} else {
				sub = large[n/q]
			}
			value -= (count - previous) % mod * sub % mod
			previous = count
		}
		large[i] = (value%mod + mod) % mod
	}
	fmt.Printf("%09d\n", large[1]*prefix[k]%mod)
}
