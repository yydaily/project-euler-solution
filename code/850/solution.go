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

func difference(n int64, start, k, end int, primes []int64) int64 {
	// h_k and h_end agree until a prime exponent exceeds k.
	var total int64
	for i := start; i < len(primes); i++ {
		p, test := primes[i], n
		for j := 0; j <= k; j++ {
			test /= p
			if test == 0 {
				return total
			}
		}
		q, common, local := n/(p*p), int64(1), int64(1)
		for e := 2; q > 0; e, q = e+1, q/p {
			high := common * (p - 1) % mod
			common = common * p % mod
			if e <= k {
				local = common
				if q >= p*p {
					total += high * difference(q, i+1, k, end, primes) % mod
				}
			} else {
				full := q
				if q >= p*p {
					full = weighted(q, i+1, end, primes)
				}
				total -= high * (full % mod) % mod
				if (e-1)%k != 0 {
					low := local * (p - 1) % mod
					local = local * p % mod
					sub := q
					if q >= p*p {
						sub = weighted(q, i+1, k, primes)
					}
					total += low * (sub % mod) % mod
				}
			}
			total %= mod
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
	doubled = (doubled - n) % mod
	if count > 1 {
		doubled = (doubled - (count-1)%mod*weighted(n, 0, end, primes)) % mod
		for k := 3; k < end; k += 2 {
			doubled = (doubled - difference(n, 0, k, end, primes)) % mod
		}
	}
	return (doubled + mod) % mod / 2
}

func main() {
	fmt.Println(solve(33557799775533))
}
