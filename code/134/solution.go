package main

import "fmt"

// Extended Euclidean algorithm for coprime a and m.
func inverse(a, m int64) int64 {
	b, x, y := m, int64(1), int64(0)
	for b != 0 {
		q := a / b
		a, b = b, a-q*b
		x, y = y, x-q*y
	}
	return (x%m + m) % m
}

func main() {
	const last = 1_000_003 // First prime above one million.
	composite := make([]bool, last+1)
	for p := 2; p*p <= last; p++ {
		if !composite[p] {
			for n := p * p; n <= last; n += p {
				composite[n] = true
			}
		}
	}

	var p1, scale, total int64 = 5, 10, 0
	for p2 := int64(7); p2 <= last; p2++ {
		if composite[p2] {
			continue
		}
		for scale <= p1 {
			scale *= 10
		}
		prefix := (p2 - p1) * inverse(scale, p2) % p2
		total += prefix*scale + p1
		p1 = p2
	}
	fmt.Println(total)
}
