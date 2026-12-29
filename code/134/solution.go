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
	composite := make([]bool, last/2+1)
	for p := 3; p*p <= last; p += 2 {
		if !composite[p/2] {
			for n := p * p; n <= last; n += 2 * p {
				composite[n/2] = true
			}
		}
	}

	var table [1000]int64
	for r := int64(1); r < 1000; r += 2 {
		if r%5 != 0 {
			table[r] = inverse(r, 1000)
		}
	}

	var p1, scale, total int64 = 5, 10, 0
	for p2 := int64(7); p2 <= last; p2 += 2 {
		if composite[p2/2] {
			continue
		}
		for scale <= p1 {
			scale *= 10
		}
		// 1 - p2*x*(2 - p2*x) = (1 - p2*x)^2 is divisible by 10^6.
		x := table[p2%1000]
		inv := x * (2 - p2*x) % scale
		if inv < 0 {
			inv += scale
		}
		total += (p1 * inv % scale) * p2
		p1 = p2
	}
	fmt.Println(total)
}
