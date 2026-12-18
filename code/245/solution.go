package main

import (
	"fmt"
	"math"
)

const limit int64 = 200_000_000_000

var primes []int64

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// Candidates are odd, greater than 2, and at most limit.
func isPrime(q int64) bool {
	for _, p := range primes {
		if p*p > q {
			break
		}
		if q%p == 0 {
			return false
		}
	}
	return true
}

func semiprimes() int64 {
	var total int64
	for _, p := range primes {
		// For n = p*q, p + q - 1 divides p^2 - p + 1.
		value := p*p - p + 1
		rest := value
		divisors := []int64{1}
		for _, r := range primes {
			if r*r > rest {
				break
			}
			if rest%r != 0 {
				continue
			}
			base := divisors
			power := int64(1)
			for rest%r == 0 {
				rest /= r
				power *= r
				for _, d := range base {
					divisors = append(divisors, d*power)
				}
			}
		}
		if rest > 1 {
			for _, d := range divisors {
				divisors = append(divisors, d*rest)
			}
		}
		for _, d := range divisors {
			q := value/d - p + 1
			if q > p && q <= limit/p && isPrime(q) {
				total += p * q
			}
		}
	}
	return total
}

func extend(m, phi int64, start int) int64 {
	var total int64
	for j := start; j < len(primes); j++ {
		p := primes[j]
		a := m * p
		high := limit / a
		if high <= p {
			break
		}
		if gcd(m, p-1) != 1 {
			continue
		}
		b := phi * (p - 1)
		diff := a - b
		// k = (a*q - 1)/(diff*q + b) increases with the last prime q.
		lowK := (a*p - 1) / (diff*p + b)
		highK := (a*high - 1) / (diff*high + b)
		for k := 2 * (lowK/2 + 1); k <= highK; k += 2 {
			den, num := a-k*diff, k*b+1
			if num%den == 0 && isPrime(num/den) {
				total += a * (num / den)
			}
		}
		if p*p < high {
			total += extend(a, b, j+1)
		}
	}
	return total
}

func main() {
	bound := int64(math.Sqrt(float64(limit)))
	composite := make([]bool, bound+1)
	for p := int64(3); p <= bound; p += 2 {
		if composite[p] {
			continue
		}
		primes = append(primes, p)
		for j := p * p; j <= bound; j += 2 * p {
			composite[j] = true
		}
	}
	total := semiprimes()
	for i, p := range primes {
		if p*p*p > limit {
			break
		}
		total += extend(p, p-1, i+1)
	}
	fmt.Println(total)
}
