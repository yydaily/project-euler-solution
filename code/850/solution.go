package main

import (
	"fmt"
	"math"
)

const mod int64 = 2 * 977676779

func weighted(n int64, start, k int, primes []int64) int64 {
	total := n % mod
	for i := start; i < len(primes); i++ {
		p := primes[i]
		if p*p > n {
			break
		}
		q, prev := n/(p*p), int64(1)
		for e := 2; q > 0; e, q = e+1, q/p {
			if (e-1)%k == 0 {
				continue
			}
			h := prev * (p - 1) % mod
			prev = prev * p % mod
			sub := q
			if q >= p*p {
				sub = weighted(q, i+1, k, primes)
			}
			total = (total + h*(sub%mod)) % mod
		}
	}
	return total
}

func solve(n int64) int64 {
	limit := int64(math.Sqrt(float64(n)))
	composite := make([]bool, limit+1)
	var primes []int64
	for p := int64(2); p <= limit; p++ {
		if composite[p] {
			continue
		}
		primes = append(primes, p)
		for j := p * p; j <= limit; j += p {
			composite[j] = true
		}
	}
	end := 0
	for v := n; v > 1; v /= 2 {
		end++
	}
	end |= 1
	count := (n + 1) / 2
	a, b := n, n+1
	if a%2 == 0 {
		a /= 2
	} else {
		b /= 2
	}
	doubled := count % mod * (a % mod) % mod * (b % mod) % mod
	for k := 1; k <= end; k += 2 {
		copies := int64(1)
		if k == end {
			copies = count - int64(k/2)
		}
		doubled = (doubled - copies%mod*weighted(n, 0, k, primes)) % mod
	}
	return (doubled + mod) % mod / 2
}

func main() {
	fmt.Println(solve(33557799775533))
}
