package main

import "fmt"

const mod int64 = 1001961001
const inv4, inv30, inv24 = 751470751, 968562301, 960212626

func cubes(t int64) int64 {
	u := t * (t + 1) % mod
	return u * u % mod * inv4 % mod
}

func fourths(t int64) int64 {
	u := t * (t + 1) % mod
	return u * (2*t + 1) % mod * (3*u - 1) % mod * inv30 % mod
}

func sevenths(t int64) int64 {
	u := t * (t + 1) % mod
	square := u * u % mod
	return square * ((3*square - 4*u + 2) % mod) % mod * inv24 % mod
}

func solve(n int) int64 {
	split := 1
	for int64(split)*int64(split)*int64(split) < int64(n) {
		split++
	}
	bound := n / split
	prefix := make([]int64, bound+1)
	large := make([]int64, split)
	for d := 1; d <= bound; d++ {
		prefix[d] = int64(d)
	}
	for p := 2; p <= bound; p++ {
		if prefix[p] != int64(p) {
			continue
		}
		for d := p; d <= bound; d += p {
			prefix[d] -= prefix[d] / int64(p)
		}
	}
	weights := [...]int64{16, 1, 0, 1}
	for d := 1; d <= bound; d++ {
		t := int64(d)
		term := prefix[d] * t % mod * t % mod * t % mod
		prefix[d] = (prefix[d-1] + weights[d%4]*term) % mod
	}

	// large[k] stores the same prefix at floor(n/k).
	for k := split - 1; k >= 1; k-- {
		x := n / k
		value := (fourths(int64(x)) - 8*fourths(int64(x/2))) % mod
		coeff := int64(31 * 64)
		for y := x / 4; y > 0; y /= 2 {
			value = (value + coeff*fourths(int64(y))) % mod
			coeff = coeff * 8 % mod
		}
		prev := int64(1)
		for left := 2; left <= x; {
			q := x / left
			right := x / q
			power := cubes(int64(right))
			var subtotal int64
			if q <= bound {
				subtotal = prefix[q]
			} else {
				subtotal = large[k*left]
			}
			value = (value - (power-prev)*subtotal) % mod
			left, prev = right+1, power
		}
		large[k] = value
	}

	var total, prev int64
	for left := 1; left <= n; {
		q := n / left
		right := n / q
		power := sevenths(int64(right))
		var subtotal int64
		if q <= bound {
			subtotal = prefix[q]
		} else {
			subtotal = large[left]
		}
		total = (total + (power-prev)*subtotal) % mod
		left, prev = right+1, power
	}
	return (total + mod) % mod
}

func main() {
	fmt.Println(solve(12345678))
}
