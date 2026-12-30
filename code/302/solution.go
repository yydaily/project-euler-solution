package main

import (
	"fmt"
	"sort"
)

const bound = 630000 // A second prime square gives 4 * p^3 < 10^18.

var primes, active []int
var divisor, phi [bound + 1]int

func gcd(x, y int) int {
	for y != 0 {
		x, y = y, x%y
	}
	return x
}

func visit(budget int64, ceiling, common int) int {
	missing, phiGCD := 0, 0
	for _, q := range active {
		if phi[q] == 1 {
			missing = max(missing, q)
		}
		phiGCD = gcd(phiGCD, phi[q])
	}
	if missing >= ceiling || int64(missing)*int64(missing) > budget {
		return 0
	}
	count := 0
	if missing == 0 && common == 1 && phiGCD == 1 {
		count++
	}
	if budget < 4 {
		return count
	}
	// Any prime absent from phi must have exponent at least three.
	for i := sort.SearchInts(primes, missing); i < len(primes); i++ {
		p := primes[i]
		if p >= ceiling || int64(p)*int64(p)*int64(p) > budget {
			break
		}
		count += extend(p, budget, common)
	}
	// Also try primes already in phi whose squares fit but cubes do not.
	for _, p := range active {
		square := int64(p) * int64(p)
		if missing <= p && p < ceiling && square <= budget && square*int64(p) > budget {
			count += extend(p, budget, common)
		}
	}
	return count
}

func extend(p int, budget int64, common int) int {
	size, old := len(active), phi[p]
	if p == 2 {
		// No smaller prime can follow. Only the exponent of 2 changes.
		other, count := 0, 0
		for _, q := range active {
			if q != 2 {
				other = gcd(other, phi[q])
			}
		}
		e := 2
		if old == 0 {
			e = 3
		}
		for left := budget >> e; left > 0; left /= 2 {
			if gcd(common, e) == 1 && gcd(other, old+e-1) == 1 {
				count++
			}
			e++
		}
		return count
	}
	if old == 0 {
		active = append(active, p)
	}
	for n := p - 1; n > 1; n /= divisor[n] {
		q := divisor[n]
		if phi[q] == 0 {
			active = append(active, q)
		}
		phi[q]++
	}
	exponent := 2
	left := budget / int64(p) / int64(p)
	if old == 0 {
		exponent = 3
		left /= int64(p)
	}
	count := 0
	for left > 0 {
		phi[p] = old + exponent - 1
		count += visit(left, p, gcd(common, exponent))
		exponent++
		left /= int64(p)
	}
	// Restore the previous factorization before trying a different prime.
	phi[p] = old
	for n := p - 1; n > 1; n /= divisor[n] {
		phi[divisor[n]]--
	}
	active = active[:size]
	return count
}

func main() {
	for p := 2; p <= bound; p++ {
		if divisor[p] != 0 {
			continue
		}
		primes = append(primes, p)
		for j := p; j <= bound; j += p {
			divisor[j] = p
		}
	}
	fmt.Println(visit(1000000000000000000-1, bound+1, 0))
}
