package main

import "fmt"

func bothOne(p, e int64) bool {
	var a, b int64 = 0, 1
	bit := int64(1)
	for bit <= e/2 {
		bit <<= 1
	}
	for ; bit > 0; bit >>= 1 {
		c := a * (2*b + p - a) % p
		d := (a*a + b*b) % p
		if e&bit == 0 {
			a, b = c, d
		} else {
			a, b = d, (c+d)%p
		}
	}
	return a == 0 && b == 1
}

func main() {
	const limit = 100000000
	composite := make([]bool, limit/2)
	factor := make([]uint16, limit/2)
	for p := 3; p*p < limit; p += 2 {
		if composite[p/2] {
			continue
		}
		for j := p * p; j < limit; j += 2 * p {
			composite[j/2] = true
		}
		for j := p * p; j < limit/2; j += 2 * p {
			factor[j] = uint16(p)
		}
	}
	total := int64(5)
	for p := int64(11); p < limit; p += 2 {
		if composite[p/2] || (p%5 != 1 && p%5 != 4) {
			continue
		}
		rest := (p - 1) / 2
		if p%4 == 1 && bothOne(p, rest) {
			continue
		}
		for rest%2 == 0 {
			rest /= 2
		}
		for rest > 1 {
			q := int64(factor[rest])
			if q == 0 {
				q = rest
			}
			if bothOne(p, (p-1)/q) {
				break
			}
			for rest%q == 0 {
				rest /= q
			}
		}
		if rest == 1 {
			total += p
		}
	}
	fmt.Println(total)
}
