package main

import "fmt"

func inverse(a, m int64) int64 {
	x, y := int64(1), int64(0)
	for m != 0 {
		x, y = y, x-a/m*y
		a, m = m, a%m
	}
	return x
}
func cube(n, mod int64) int64 { n %= mod; return n * n % mod * n % mod }
func first(a, b int64) int64 {
	primes := []int64{2, 3, 5, 7, 11, 13, 17}
	step := a*a*a*a*a*a + 27*b*b
	for _, p := range primes {
		if 6*a%p == 0 {
			for step%p == 0 {
				step /= p
			}
		}
	}
	root := -(a*a*a + 3*b) * inverse(2*a*a, step) % step
	roots := []int64{(root + step) % step}
	// At each exceptional prime keep all lifts attaining the highest power.
	for _, p := range primes {
		if 6*a%p != 0 {
			continue
		}
		for power := p; ; power *= p {
			var lifted []int64
			for _, r := range roots {
				for x := r; x < r+p*step; x += step {
					if (cube(x, power)+b)%power == 0 && (cube(x+a, power)+b)%power == 0 {
						lifted = append(lifted, x)
					}
				}
			}
			if len(lifted) == 0 {
				break
			}
			roots = lifted
			step *= p
		}
	}
	best := roots[0]
	for _, x := range roots {
		best = min(best, x)
	}
	return best
}
func main() {
	var total int64
	for a := int64(1); a <= 18; a++ {
		for b := int64(1); b <= 1900; b++ {
			total += first(a, b)
		}
	}
	fmt.Println(total)
}
