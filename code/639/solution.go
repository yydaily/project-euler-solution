package main

import (
	"fmt"
)

const mod = 1000000007
const degree = 50
const small = 10000

type vector [degree + 1]int64

var choose [degree + 2][degree + 2]int64
var inv [degree + 2]int64
var sums [small + 1]vector
var primes []int64
var prefix [][degree + 1]int32

func powerSums(q int64, row *vector) {
	row[0] = q % mod
	x := (q + 1) % mod
	value := x
	for k := 1; k <= degree; k++ {
		value = value * x % mod
		s := value - 1
		for j := 0; j < k; j++ {
			s -= choose[k+1][j] * row[j] % mod
		}
		row[k] = (s%mod + mod) * inv[k+1] % mod
	}
}
func visit(q int64, start int, weights *vector) int64 {
	// q = floor(n/d). Each new prime starts at exponent two.
	var scratch, next vector
	row := &scratch
	if q > small {
		powerSums(q, row)
	} else {
		row = &sums[q]
	}
	var total int64
	for k := 1; k <= degree; k++ {
		total += row[k] * weights[k] % mod
	}
	for i := start; i < len(primes); {
		p := primes[i]
		child := q / (p * p)
		if child == 0 {
			break
		}
		end := i + 1
		// No higher power or larger prime is possible below these leaves.
		if child < p {
			limit := q / child
			for end < len(primes) && primes[end]*primes[end] <= limit {
				end++
			}
		}
		for k := 1; k <= degree; k++ {
			factor := int64(prefix[end][k]-prefix[i][k]) + mod
			next[k] = weights[k] * factor % mod
		}
		for ; child > 0; child /= p {
			total += visit(child, end, &next)
		}
		i = end
	}
	return total % mod
}
func solve() int64 {
	const limit = 1000000
	composite := make([]bool, limit+1)
	primes = primes[:0]
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		primes = append(primes, int64(p))
		if p <= limit/p {
			for i := p * p; i <= limit; i += p {
				composite[i] = true
			}
		}
	}
	inv[1] = 1
	choose[0][0] = 1
	for i := 1; i <= degree+1; i++ {
		if i > 1 {
			inv[i] = mod - mod/int64(i)*inv[mod%i]%mod
		}
		choose[i][0] = 1
		for j := 1; j <= i; j++ {
			choose[i][j] = (choose[i-1][j] + choose[i-1][j-1]) % mod
		}
	}
	prefix = make([][degree + 1]int32, len(primes)+1)
	for i, p := range primes {
		v := int64(1)
		for k := 1; k <= degree; k++ {
			v = v * p % mod
			prefix[i+1][k] = int32((int64(prefix[i][k]) + v - v*v%mod + mod) % mod)
		}
	}
	for q := 1; q <= small; q++ {
		value := int64(1)
		for k := 0; k <= degree; k++ {
			sums[q][k] = (sums[q-1][k] + value) % mod
			value = value * int64(q) % mod
		}
	}
	var weights vector
	for k := 1; k <= degree; k++ {
		weights[k] = 1
	}
	return visit(limit*limit, 0, &weights)
}
func main() { fmt.Println(solve()) }
