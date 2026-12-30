package main

import "fmt"

func gcd(x, y int) int {
	for y != 0 {
		x, y = y, x%y
	}
	return x
}

func divisors(n int, factor []uint16, values []int) []int {
	values = append(values[:0], 1)
	for n > 1 {
		p, size := 2, len(values)
		if n%2 != 0 {
			p = int(factor[n/2])
			if p == 0 {
				p = n
			}
		}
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
	// Only odd composites need a stored factor, at most sqrt(bound).
	factor := make([]uint16, bound/2+1)
	for p := 3; p*p <= bound; p += 2 {
		if factor[p/2] == 0 {
			for i := p * p; i <= bound; i += 2 * p {
				factor[i/2] = uint16(p)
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
