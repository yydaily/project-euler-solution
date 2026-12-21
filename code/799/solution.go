package main

import (
	"fmt"
	"math"
)

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func count(k int64) int {
	pairs := [][2]int64{{k, 1}}
	rest := (k*k + 1) / 2
	for p := int64(5); rest > 1; p += 4 {
		if p*p > rest {
			p = rest
		}
		if rest%p != 0 {
			continue
		}
		e := 0
		for rest%p == 0 {
			rest /= p
			e++
		}
		a, b := p, k%p
		for b > p/b {
			a, b = b, a%b
		}
		u, v := b, int64(math.Sqrt(float64(p-b*b)))
		if u*u+v*v != p {
			panic("Invalid factor")
		}
		if (k*u+v)%p != 0 {
			v = -v
		}
		// Range visits only the pairs present at the start of this prime.
		for _, pair := range pairs {
			x, y := pair[0], pair[1]
			for j := 0; j < e; j++ {
				a, b = (x*u+y*v)/p, (y*u-x*v)/p
				x, y = a*u+b*v, b*u-a*v
				pairs = append(pairs, [2]int64{x, y})
			}
		}
	}
	hits := 0
	for _, pair := range pairs {
		if abs(pair[0])%6 == 5 && abs(pair[1])%6 == 5 {
			hits++
		}
	}
	return (hits + 1) / 2
}

func solve(target int) int64 {
	const cutoff, block = 10000, 200000
	var primes [][3]int
	for p := 5; p < cutoff; p += 4 {
		prime := true
		for d := 3; d*d <= p; d += 2 {
			if p%d == 0 {
				prime = false
				break
			}
		}
		if !prime {
			continue
		}
		r := 1
		for (r*r+1)%p != 0 {
			r++
		}
		inv := (p + 1) / 6
		if p%6 == 1 {
			inv = (5*p + 1) / 6
		}
		primes = append(primes, [3]int{p, (1 + r) * inv % p, (p + 1 - r) * inv % p})
	}
	rest, ways := make([]int64, block), make([]int, block)
	for start := 1; ; start += block {
		for i := 0; i < block; i++ {
			k := int64(6*(start+i) - 1)
			rest[i], ways[i] = (k*k+1)/2, 1
		}
		for _, row := range primes {
			p := row[0]
			for _, root := range row[1:] {
				for i := (root + p - start%p) % p; i < block; i += p {
					z, factor := rest[i]/int64(p), 2
					for z%int64(p) == 0 {
						z /= int64(p)
						factor++
					}
					ways[i] *= factor
					rest[i] = z
				}
			}
		}
		for i, bound := range ways {
			for z := rest[i]; z >= cutoff; z /= cutoff {
				bound *= 2
			}
			n := int64(start + i)
			if bound > 2*target && count(6*n-1) > target {
				return n * (3*n - 1) / 2
			}
		}
	}
}

func main() {
	fmt.Println(solve(100))
}
