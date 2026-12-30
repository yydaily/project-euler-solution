package main

import "fmt"

const mod = 999999017

func triangle(x int64) int64 {
	x %= mod
	return x * (x + 1) / 2 % mod
}

func main() {
	const n, limit = 99999999019, 2000000
	small := make([]int64, limit+1)
	for i := 1; i <= limit; i++ {
		small[i] = int64(i)
	}
	for p := 2; p <= limit; p++ {
		if small[p] == int64(p) {
			for j := p; j <= limit; j += p {
				small[j] -= small[j] / int64(p)
			}
		}
	}
	for i := 1; i <= limit; i++ {
		small[i] = (small[i-1] + int64(i)*small[i]) % mod
	}
	const last = n / (limit + 1)
	large := make([]int64, last+1)
	total := int64(n)
	for i := int64(last); i >= 1; i-- {
		x := n / i
		y := x % mod
		value := y * (y + 1) % mod * (2*y + 1) % mod * ((mod + 1) / 6) % mod
		// Combine both sides of the hyperbola using a single quotient.
		value -= triangle(x)
		d := int64(2)
		for ; d*d <= x; d++ {
			q := x / d
			var sub int64
			if q <= limit {
				sub = small[q]
			} else {
				sub = large[i*d]
			}
			value -= (d*sub + triangle(q)*(small[d]-small[d-1])) % mod
		}
		value += triangle(d-1) * small[d-1] % mod
		large[i] = (value%mod + mod) % mod
		total += large[i]
	}
	for j := int64(1); j <= limit; j++ {
		total += (n/j - last) % mod * (small[j] - small[j-1]) % mod
	}
	fmt.Println((total%mod + mod) % mod * ((mod + 1) / 2) % mod)
}
