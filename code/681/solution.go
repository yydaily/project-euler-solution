package main

import (
	"fmt"
	"math"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func tail(x, y, r, s, limit int64) int64 {
	// Since g and v are positive, s <= b < a+x+y and u <= limit.
	if s >= r*limit*limit+x+y {
		return 0
	}
	var total int64
	for u := int64(1); r*u*u*u*u <= s*limit*limit; u++ {
		a := r * u * u
		v := int64(math.Sqrt(float64(a / s)))
		if s*v*v < a {
			v++
		}
		for ; u*v <= limit && s*v*v < min(3*a, a+x+y); v++ {
			b := s * v * v
			lo, hi := (y+a-1)/a, limit/(u*v)
			if b > a {
				hi = min(hi, (x+y-1)/(b-a))
			}
			step := int64(1)
			if (a+b)%2 == 1 {
				if lo%2 != (x+y)%2 {
					lo++
				}
				step = 2
			} else if (x+y)%2 == 1 {
				continue
			}
			if lo > hi || gcd(a, b) != 1 {
				continue
			}
			count := (hi-lo)/step + 1
			sum := count * (2*lo + (count-1)*step) / 2
			total += count*(x+y) + (a+b)*sum
		}
	}
	return total
}
func solve(n int64) int64 {
	root, prime := make([]int16, n+1), make([]int32, n+1)
	for i := int64(1); i*i <= n; i++ {
		for j := i * i; j <= n; j += i * i {
			root[j] = int16(i)
		}
	}
	for i := int64(2); i <= n; i++ {
		if prime[i] == 0 {
			for j := i; j <= n; j += i {
				prime[j] = int32(i)
			}
		}
	}
	var divs [256]int64
	divs[0] = 1
	var result int64
	for x := int64(1); x*x <= n; x++ {
		for y := x; x*y*y*y <= n*n; y++ {
			m := int64(root[x*y])
			h := x * y / (m * m)
			limit := n / (h * m)
			length := 1
			for q := h; q > 1; q /= int64(prime[q]) {
				for i := 0; i < length; i++ {
					divs[length+i] = divs[i] * int64(prime[q])
				}
				length *= 2
			}
			for _, r := range divs[:length] {
				result += tail(x, y, r, h/r, limit)
			}
		}
	}
	return result
}
func main() { fmt.Println(solve(1000000)) }
