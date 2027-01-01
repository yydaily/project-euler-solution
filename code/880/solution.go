package main

import (
	"fmt"
	"math"
)

const mod int64 = 1031*1031*1031 + 2

func solve(n int64) int64 {
	bound := int64(1)
	for bound*bound*bound*bound <= 4*n {
		bound++
	}
	cube := make([]bool, 12*bound+1)
	for i := int64(1); i*i*i <= 12*bound; i++ {
		cube[i*i*i] = true
	}
	prime := make([]int64, bound)
	excluded := make([]int64, 3*bound)
	for p := int64(2); p < bound; p++ {
		if prime[p] == 0 {
			for i := p; i < bound; i += p {
				prime[i] = p
			}
		}
	}
	var sum int64
	for start := int64(1); start <= 2; start++ {
		div := start * start
		limit := 3*bound - 1
		for b := start; b < bound; b += 2 {
			for limit > 0 {
				u := b + 4*limit
				if b*u*u*u <= div*n {
					break
				}
				limit--
			}
			if limit == 0 {
				break
			}
			last := limit
			if 2*b+bound-1 < last {
				last = 2*b + bound - 1
			}
			// Tag excluded multiples with b, so no clearing pass is needed.
			for d := b; d > 1; {
				p := prime[d]
				for i := p; i <= last; i += p {
					excluded[i] = b
				}
				for d%p == 0 {
					d /= p
				}
			}
			for a := int64(1); a <= last; a++ {
				if excluded[a] == b {
					continue
				}
				u, v := b+4*a, a-2*b
				if v < 0 {
					v = -v
				}
				x := b * u * u * u / div
				y := 4 * a * v * v * v / div
				if y == 0 || y > n {
					continue
				}
				if (div == 1 && cube[b] && cube[4*a]) || (div == 4 && cube[2*b] && cube[a]) {
					continue
				}
				q := n / x
				if y > x {
					q = n / y
				}
				t := int64(math.Sqrt(float64(q)))
				for (t+1)*(t+1) <= q {
					t++
				}
				for t*t > q {
					t--
				}
				h, k := t*(t+1)/2, 2*t+1
				if k%3 == 0 {
					k /= 3
				} else {
					h /= 3
				}
				sum = (sum + (x+y)%mod*(h%mod*k%mod)) % mod
			}
		}
	}
	return sum
}

func main() {
	fmt.Println(solve(1000000000000000))
}
