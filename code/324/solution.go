package main

import "fmt"

const mod = 100000007
const states = 512

func fillLayer(mask, above int, edges *[]int) {
	if mask == states-1 {
		*edges = append(*edges, above)
		return
	}
	bit := (mask + 1) &^ mask
	fillLayer(mask|bit, above|bit, edges)
	if bit&0b100100100 == 0 && mask&(bit<<1) == 0 {
		fillLayer(mask|bit|(bit<<1), above, edges)
	}
	if bit < 64 && mask&(bit<<3) == 0 {
		fillLayer(mask|bit|(bit<<3), above, edges)
	}
}

func initial() []int64 {
	var edges [states][]int
	for i := range edges {
		fillLayer(i, 0, &edges[i])
	}
	var ways [states]int64
	ways[0] = 1
	terms := make([]int64, 2*states)
	for t := range terms {
		terms[t] = ways[0]
		for step := 0; step < 2; step++ {
			var next [states]int64
			for i, count := range ways {
				if count == 0 {
					continue
				}
				for _, j := range edges[i] {
					next[j] += count
				}
			}
			for i := range ways {
				ways[i] = next[i] % mod
			}
		}
	}
	return terms
}

func inverse(a int64) int64 {
	v := int64(1)
	for n := mod - 2; n > 0; n /= 2 {
		if n%2 == 1 {
			v = v * a % mod
		}
		a = a * a % mod
	}
	return v
}

// Berlekamp-Massey over the prime field.
func recurrence(terms []int64) []int64 {
	var c, old [2*states + 1]int64
	c[0], old[0] = 1, 1
	order, shift, previous := 0, 1, 0
	last := int64(1)
	for i, value := range terms {
		err := value
		for j := 1; j <= order; j++ {
			err = (err + c[j]*terms[i-j]) % mod
		}
		if err != 0 {
			saved := c
			factor := err * inverse(last) % mod
			for j := 0; j <= previous; j++ {
				c[j+shift] = (c[j+shift] + mod - factor*old[j]%mod) % mod
			}
			if 2*order <= i {
				previous, order = order, i+1-order
				old, last, shift = saved, err, 0
			}
		}
		shift++
	}
	coeff := make([]int64, order)
	for i := range coeff {
		coeff[i] = (mod - c[i+1]) % mod
	}
	return coeff
}

func multiply(a, b, coeff []int64) []int64 {
	d := len(coeff)
	c := make([]int64, 2*d-1)
	for i, x := range a {
		for j, y := range b {
			c[i+j] += x * y
		}
	}
	for i := 2*d - 2; i >= d; i-- {
		x := c[i] % mod
		for j, y := range coeff {
			c[i-1-j] += x * y
		}
	}
	for i := 0; i < d; i++ {
		c[i] %= mod
	}
	return c[:d]
}

func solve(exponent int) int64 {
	terms := initial()
	coeff := recurrence(terms)
	// Index in the even-height sequence is 5 * 10^(exponent-1).
	poly := make([]int64, len(coeff))
	poly[5] = 1
	for i := 1; i < exponent; i++ {
		square := multiply(poly, poly, coeff)
		fourth := multiply(square, square, coeff)
		eighth := multiply(fourth, fourth, coeff)
		poly = multiply(eighth, square, coeff)
	}
	var result int64
	for i, v := range poly {
		result += v * terms[i]
	}
	return result % mod
}

func main() { fmt.Println(solve(10000)) }
