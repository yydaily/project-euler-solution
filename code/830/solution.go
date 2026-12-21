package main

import (
	"fmt"
)

func power(a, e, mod int64) int64 {
	value := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			value = value * a % mod
		}
		a = a * a % mod
	}
	return value
}

func residue(n, p int64) int64 {
	mod, phi := p*p*p, p*p*(p-1)
	count := 3 * p
	if n < count {
		count = n + 1
	}
	diff := make([]int64, count)
	for i := range diff {
		diff[i] = power(int64(i), n, mod)
	}
	// Keep the unit even when the binomial coefficient is zero modulo p^3.
	unit, exponent, total := int64(1), int64(0), int64(0)
	for j := int64(0); j < count; j++ {
		choose := unit * power(p, exponent, mod) % mod
		total = (total + choose*diff[0]%mod*power(2, n-j, mod)) % mod
		if j+1 == count {
			break
		}
		for i := int64(0); i < count-j-1; i++ {
			diff[i] = (diff[i+1] - diff[i] + mod) % mod
		}
		a, b := n-j, j+1
		for a%p == 0 {
			a /= p
			exponent++
		}
		for b%p == 0 {
			b /= p
			exponent--
		}
		unit = unit * (a % mod) % mod * power(b, phi-1, mod) % mod
	}
	return total
}

func solve(n int64) int64 {
	answer, product := int64(0), int64(1)
	for _, p := range []int64{83, 89, 97} {
		mod, phi := p*p*p, p*p*(p-1)
		delta := (residue(n, p) - answer%mod + mod) % mod
		step := delta * power(product%mod, phi-1, mod) % mod
		answer += product * step
		product *= mod
	}
	return answer
}

func main() {
	fmt.Println(solve(1000000000000000000))
}
