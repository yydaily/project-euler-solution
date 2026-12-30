package main

import "fmt"

const mod int64 = 1000000007

type counter struct {
	rows      [][]int64
	exponents []int
	inv       []int64
}

func (c *counter) partitions(left, minimum, repeat, depth int) int64 {
	if left == 0 {
		value := int64(1)
		for _, e := range c.exponents {
			value = value * c.rows[depth][e] % mod
		}
		return value
	}
	var total int64
	upper := left
	if depth == 0 {
		upper = min(upper, c.exponents[len(c.exponents)-1])
	}
	for length := minimum; length <= upper; length++ {
		if length < left && left < 2*length {
			continue
		}
		copies := 1
		if length == minimum {
			copies += repeat
		}
		row := c.rows[depth+1]
		if length == left {
			// Only the requested coefficients are read at a leaf.
			for _, e := range c.exponents {
				var acc int64
				for j := e; j >= 0; j -= length {
					acc += c.rows[depth][j]
				}
				row[e] = acc % mod
			}
		} else {
			// Append a factor 1/(1-x^length) to the generating function.
			for e, v := range c.rows[depth] {
				if e >= length {
					v += row[e-length]
				}
				if v >= mod {
					v -= mod
				}
				row[e] = v
			}
		}
		value := c.partitions(left-length, length, copies, depth+1)
		value = value * c.inv[length] % mod * c.inv[copies] % mod
		if length%2 == 1 {
			total += value
		} else {
			total -= value
		}
	}
	return (total%mod + mod) % mod
}
func solve(n, k int) int64 {
	var c counter
	composite := make([]bool, n+1)
	for p := 2; p <= n; p++ {
		if composite[p] {
			continue
		}
		for j := p * p; j <= n; j += p {
			composite[j] = true
		}
		e := 0
		for q := n / p; q > 0; q /= p {
			e += q
		}
		c.exponents = append(c.exponents, e)
	}
	c.inv = make([]int64, k+1)
	c.inv[1] = 1
	for i := int64(2); i <= int64(k); i++ {
		c.inv[i] = mod - mod/i*c.inv[mod%i]%mod
	}
	c.rows = make([][]int64, k+1)
	for i := range c.rows {
		c.rows[i] = make([]int64, c.exponents[0]+1)
	}
	c.rows[0][0] = 1
	return c.partitions(k, 1, 0, 0)
}
func main() { fmt.Println(solve(10000, 30)) }
