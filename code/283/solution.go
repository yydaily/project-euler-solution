package main

import "fmt"

func gcd(x, y int) int {
	for y != 0 {
		x, y = y, x%y
	}
	return x
}

func divisors(n int, factor []int32, values []int) []int {
	values = append(values[:0], 1)
	for n > 1 {
		p, size := int(factor[n]), len(values)
		for n%p == 0 {
			n /= p
			for _, d := range values[len(values)-size:] {
				values = append(values, d*p)
			}
		}
	}
	return values
}

func solve(limit int) int64 {
	bound := 4 * limit * limit
	factor := make([]int32, bound+1)
	for i := 2; i <= bound; i++ {
		factor[i] = int32(i)
	}
	for p := 2; p*p <= bound; p++ {
		if factor[p] == int32(p) {
			for i := p * p; i <= bound; i += p {
				factor[i] = int32(p)
			}
		}
	}
	var first, second []int
	buckets := make([][]int, 2*limit)
	var total int64
	for r := 2; r <= limit; r += 2 {
		square := r * r
		first = divisors(square, factor, first)
		for x := 1; x*x <= 3*square; x++ {
			g := gcd(x, r)
			u, v := x/g, r/g
			t := u*u + v*v
			for _, a := range first {
				buckets[a%u] = append(buckets[a%u], a)
			}
			second = divisors(t, factor, second)
			for _, b := range second {
				c := t / b
				// a must be congruent to -g*c modulo u.
				for _, a := range buckets[(u-g*c%u)%u] {
					h := square / a
					d, e := int64(a)*int64(b), int64(h)*int64(c)
					if d <= e && d >= int64(u*x-r*v) && (e+int64(r*v))%int64(u) == 0 && gcd(b, h) == 1 {
						total += 2 * (int64(x) + (d+e+int64(2*r*v))/int64(u))
					}
				}
			}
			for _, a := range first {
				buckets[a%u] = buckets[a%u][:0]
			}
		}
	}
	return total
}

func main() { fmt.Println(solve(2000)) }
