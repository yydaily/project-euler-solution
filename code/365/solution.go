package main

import "fmt"

func oddPrime(p int) bool {
	for d := 3; d*d <= p; d += 2 {
		if p%d == 0 {
			return false
		}
	}
	return true
}

func inverse(x, p int) int {
	r := 1
	for e := p - 2; e > 0; e /= 2 {
		if e%2 == 1 {
			r = r * x % p
		}
		x = x * x % p
	}
	return r
}

func lucas(n, k int64, p int) int {
	num, den := 1, 1
	for k > 0 {
		a, b := int(n%int64(p)), int(k%int64(p))
		if b > a {
			return 0
		}
		for j := 1; j <= b; j++ {
			num = num * (a - j + 1) % p
			den = den * j % p
		}
		n /= int64(p)
		k /= int64(p)
	}
	return num * inverse(den, p) % p
}

func main() {
	var p, residue []int
	for q := 1001; q < 5000; q += 2 {
		if !oddPrime(q) {
			continue
		}
		p = append(p, q)
		residue = append(residue, lucas(1_000_000_000_000_000_000, 1_000_000_000, q))
	}
	size := len(p)
	inv, digit := make([][]int, size), make([][]int, size)
	for i := range p {
		inv[i], digit[i] = make([]int, size), make([]int, size)
		for j := i + 1; j < size; j++ {
			inv[i][j] = inverse(p[i], p[j])
			digit[i][j] = (residue[j] - residue[i] + p[j]) * inv[i][j] % p[j]
		}
	}

	// next[k] is the first index at or after k with nonzero residue.
	next := make([]int, size+1)
	next[size] = size
	for k := size - 1; k >= 0; k-- {
		next[k] = k
		if residue[k] == 0 {
			next[k] = next[k+1]
		}
	}

	// x = residue[i] + p[i] * (digit[i][j] + p[j] * last).
	var total int64
	for i := range p {
		for j := i + 1; j < size; j++ {
			a := digit[i][j]
			base, step := int64(residue[i]+p[i]*a), int64(p[i]*p[j])
			if base == 0 {
				for k := next[j+1]; k < size; k = next[k+1] {
					last := digit[i][k] * inv[j][k] % p[k]
					total += step * int64(last)
				}
				continue
			}
			for k := j + 1; k < size; k++ {
				last := (digit[i][k] - a + p[k]) * inv[j][k] % p[k]
				total += base + step*int64(last)
			}
		}
	}
	fmt.Println(total)
}
