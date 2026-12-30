package main

import "fmt"

func triangle(n int64) int64 { return n * (n + 1) / 2 }

func axes(limit int64) int64 {
	var total int64
	// Group R = q*(2*j+1) by its largest power-of-two divisor q.
	for q := int64(1); q <= limit; q *= 2 {
		n, h := (limit/q-1)/2, (q-1)/2
		linear := triangle(n)
		square := n * (n + 1) * (2*n + 1) / 6
		base := q*(2*square+linear) + h*(2*linear+n+1)
		total += 4*q*base - q*(square+linear)
		if q > 1 {
			total -= 2 * q * square
		}
	}
	return total
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return abs(a)
}

func power(x, e int64) int64 {
	r := int64(1)
	for ; e > 0; e-- {
		r *= x
	}
	return r
}

func complexPower(x, y, e int64) (int64, int64) {
	a, b := int64(1), int64(0)
	for ; e > 0; e-- {
		a, b = a*x-b*y, a*y+b*x
	}
	return a, b
}

type point struct{ x, y, d int64 }

func extra(a, b, limit int64) int64 {
	seen := make(map[point]bool)
	for u := int64(2); 2*power(u*u+1, a) <= limit; u++ {
		for v := int64(1); v < u; v++ {
			c := u*u + v*v
			den := power(c, a)
			if 2*den > limit {
				break
			}
			if c%2 == 0 || gcd(u, v) != 1 {
				continue
			}
			x, y := u*u-v*v, 2*u*v
			scale := a * power(c, a-b)
			for j := 0; j < 4; j++ {
				h, k := complexPower(x, y, b)
				s, t := complexPower(x, -y, a)
				re, im := scale*h+b*s, scale*k+b*t
				g := gcd(gcd(re, im), den)
				seen[point{re / g, im / g, den / g}] = true
				seen[point{re / g, -im / g, den / g}] = true
				x, y = -y, x
			}
		}
	}
	var total int64
	for p := range seen {
		total += (abs(p.x) + abs(p.y)) * triangle(limit/((a+b)*p.d))
	}
	return total
}

func main() {
	const limit = 1000000
	total := axes(limit)
	for a := int64(2); 2*power(5, a) <= limit; a++ {
		for b := int64(1); b < a; b++ {
			if gcd(a, b) == 1 {
				total += extra(a, b, limit)
			}
		}
	}
	fmt.Println(total)
}
