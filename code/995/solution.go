package main

import (
	"fmt"
	"math"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
func power(g, i, p int) int {
	r := 1
	for i > 0 {
		if i%2 == 1 {
			r = r * g % p
		}
		g = g * g % p
		i /= 2
	}
	return r
}

func solve(n int) string {
	const limit = 4000000
	composite := make([]bool, limit+1)
	composite[1] = true
	for i := 2; i*i <= limit; i++ {
		if !composite[i] {
			for j := i * i; j <= limit; j += i {
				composite[j] = true
			}
		}
	}
	total := 0.0
	for p := 3; p < n; p += 2 {
		if composite[p] {
			continue
		}
		size := p - 1
		var divs []int
		for i := 1; i <= size; i++ {
			if size%i == 0 {
				divs = append(divs, i)
			}
		}
		g := 2
		for {
			ok := true
			for _, d := range divs {
				if d < size && power(g, d, p) == 1 {
					ok = false
					break
				}
			}
			if ok {
				break
			}
			g++
		}
		least := make([]int, p)
		best := make([]float64, p)
		for _, d := range divs {
			least[d] = limit + 1
			best[d] = 1e100
		}
		r := 1
		for i := 1; i < size; i++ {
			r = r * g % p
			order := size / gcd(i, size)
			q := r
			for q < least[order] && composite[q] {
				q += p
			}
			if q < least[order] {
				least[order] = q
			}
		}

		// Extend the covered subgroup of size h by a cyclic quotient.
		best[1] = 0
		for _, h := range divs {
			for _, order := range divs {
				step := order / gcd(order, h)
				if step == 1 {
					continue
				}
				if least[order] > limit {
					panic("increase sieve")
				}
				cost := best[h] + float64(step-1)*math.Log10(float64(least[order]))
				dest := h * step
				if cost < best[dest] {
					best[dest] = cost
				}
			}
		}
		total += best[size]
	}
	exponent := int(total)
	return fmt.Sprintf("%.5fe%d", math.Pow(10, total-float64(exponent)), exponent)
}

func main() {
	fmt.Println(solve(20000))
}
