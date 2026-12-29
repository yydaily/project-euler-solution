package main

import "fmt"

func sameDigits(a, b int64) bool {
	var counts [10]int
	for ; a > 0; a /= 10 {
		counts[a%10]++
	}
	for ; b > 0; b /= 10 {
		counts[b%10]--
	}
	return counts == [10]int{}
}

func main() {
	const limit = 9999999
	const cutoff = 215 // 215^3 <= limit < 216^3.
	const maxPrime = limit / (cutoff + 1)
	composite := make([]bool, maxPrime+1)
	var primes []int64
	for p := int64(2); p <= maxPrime; p++ {
		if composite[p] {
			continue
		}
		if p > cutoff {
			primes = append(primes, p)
		}
		for j := p * p; j <= maxPrime; j += p {
			composite[j] = true
		}
	}

	// A factor <= 215 forces n/phi(n) >= 215/214. Require a strict improvement.
	best, bestPhi := int64(cutoff), int64(cutoff-1)
	high := 0
	for i := len(primes) - 1; i >= 0; i-- {
		p := primes[i]
		if p*p > limit {
			continue
		}
		if p*bestPhi >= (p-1)*best {
			break
		}
		// As p decreases, the largest feasible q never decreases.
		for high < len(primes) && p*primes[high] <= limit {
			high++
		}
		for j := high - 1; j > i; j-- {
			q := primes[j]
			n := p * q
			phi := (p - 1) * (q - 1)
			if n*bestPhi >= best*phi {
				break // Smaller q only increases the ratio.
			}
			if (n-phi)%9 != 0 {
				continue
			}
			if sameDigits(n, phi) {
				best, bestPhi = n, phi
				break
			}
		}
	}
	if best == cutoff {
		panic("no candidate below the ratio bound")
	}
	fmt.Println(best)
}
