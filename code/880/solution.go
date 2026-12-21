package main

import (
	"fmt"
	"math"
)

const mod int64 = 1031*1031*1031 + 2

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func solve(n int64) int64 {
	bound := int64(1)
	for bound*bound*bound*bound <= 4*n {
		bound++
	}
	cube := make([]bool, 12*bound+1)
	for i := int64(1); i*i*i <= 12*bound; i++ {
		cube[i*i*i] = true
	}
	var sum int64
	for b := int64(1); b < bound; b++ {
		div := int64(1)
		if b%2 == 0 {
			div = 4
		}
		for a := int64(1); a < 2*b+bound; a++ {
			u, v := b+4*a, a-2*b
			if v < 0 {
				v = -v
			}
			x := b * u * u * u / div
			if x > n {
				break
			}
			y := 4 * a * v * v * v / div
			if y == 0 || y > n || gcd(a, b) != 1 {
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
	return sum
}

func main() {
	fmt.Println(solve(1000000000000000))
}
