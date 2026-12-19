package main

import "fmt"

const mod int64 = 135707531

func pairs(length, d int64) int64 {
	k := (length - 1) / d
	return length + k*(2*length-(k+1)*d)
}

func main() {
	const limit = 12345
	x, y := int64(limit+1), int64(6790)
	v := x * y
	phi := make([]int64, limit+1)
	jordan := make([]int64, limit+1)
	for i := int64(1); i <= limit; i++ {
		phi[i] = i
		jordan[i] = i * i
	}
	for p := int64(2); p <= limit; p++ {
		if phi[p] != p {
			continue
		}
		for j := p; j <= limit; j += p {
			phi[j] -= phi[j] / p
			jordan[j] -= jordan[j] / (p * p)
		}
	}
	var g1, g2 int64
	for d := int64(1); d <= limit; d++ {
		count := (pairs(x, d)*pairs(y, d) - v) / 2 % mod
		g1 = (g1 + phi[d]*count) % mod
		g2 = (g2 + jordan[d]*count) % mod
	}
	inv2, inv3 := (mod+1)/2, (mod+1)/3
	inv6 := inv2 * inv3 % mod
	c2 := v * (v - 1) / 2 % mod
	c3 := c2 * (v - 2) % mod * inv3 % mod
	c4 := c3 * (v - 3) % mod * inv2 % mod * inv2 % mod
	lines3 := g1 - c2
	lines4 := (g2 - 3*g1 + 2*c2) * inv2 % mod
	general := (c4 - (v-3)*lines3 + 3*lines4) % mod
	widths := x * x * (x*x - 1) / 12 % mod
	vertical := y * y * (y*y - 1) / 12 % mod * x % mod
	inner := ((y*y-1)*(11*widths+x*(x-1)/2) + 6*widths) % mod
	area := (y*y*inner - 6*(g2-vertical)) % mod * inv6 % mod * inv6 % mod
	boundary := ((v-2)*g1 - 2*(g2-g1)) % mod
	answer := general + area - boundary + 2*(c3-lines3)
	fmt.Println((answer%mod + mod) % mod)
}
