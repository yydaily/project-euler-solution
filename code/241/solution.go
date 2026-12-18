package main

import "fmt"

const limit int64 = 1_000_000_000_000_000_000

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func search(n, sigma, target, minimum int64) int64 {
	// The remaining coprime factor must have quotient target*n/(2*sigma).
	numerator := target * (n / 2)
	if numerator == sigma {
		return n
	}
	if numerator < sigma {
		return 0
	}
	den := sigma / gcd(numerator, sigma)
	if den > limit/n || gcd(den, n) != 1 {
		return 0
	}

	addPrime := func(p, lower int64) int64 {
		if p < minimum || n%p == 0 {
			return 0
		}
		var total int64
		power, divisorSum := int64(1), int64(1)
		for power <= limit/n/p {
			power *= p
			divisorSum += power
			total += search(n*power, sigma*divisorSum, target, lower)
		}
		return total
	}

	if den > 1 {
		p := int64(3)
		for p*p <= den && den%p != 0 {
			p += 2
		}
		if p*p > den {
			p = den
		}
		return addPrime(p, minimum)
	}
	// An integer quotient >= 2 requires a prime below 29.
	var total int64
	for _, p := range []int64{3, 5, 7, 11, 13, 17, 19, 23} {
		total += addPrime(p, p+1)
	}
	return total
}

func main() {
	var total int64
	for t := int64(3); t <= 13; t += 2 {
		for n := int64(2); n <= limit; n *= 2 {
			total += search(n, 2*n-1, t, 3)
		}
	}
	fmt.Println(total)
}
