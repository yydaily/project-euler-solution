package main

import (
	"fmt"
	"math"
)

func solve(limit int) int64 {
	const mod = 1000000007
	root := int(math.Sqrt(float64(limit)))
	composite := make([]bool, root+1)
	var primes []int
	for p := 3; p <= root; p += 2 {
		if composite[p] {
			continue
		}
		primes = append(primes, p)
		for j := p * p; j <= root; j += 2 * p {
			composite[j] = true
		}
	}
	block := max(32768, root)
	factors := make([]int32, block)
	omega := make([]byte, block)
	n := int64(limit) * int64(limit)
	var c [16]int64
	for lo := 1; lo <= limit; lo += 2 * block {
		size := min(block, (limit-lo)/2+1)
		for j := 0; j < size; j++ {
			factors[j], omega[j] = 1, 0
		}
		for _, p := range primes {
			for _, step := range [2]int{p, p * p} {
				first := (lo + step - 1) / step * step
				if first%2 == 0 {
					first += step
				}
				for j := (first - lo) / 2; j < size; j += step {
					if step == p {
						factors[j] *= int32(p)
						omega[j]++
					} else {
						factors[j] = 0
					}
				}
			}
		}

		// Pair each odd squarefree d with 2*d. At most one large prime remains.
		for j := 0; j < size; j++ {
			if factors[j] == 0 {
				continue
			}
			d := int64(lo + 2*j)
			k := omega[j]
			if int64(factors[j]) < d {
				k++
			}
			q := n / (d * d)
			c[k] += q
			c[k+1] += q / 4
		}
	}
	for j := 15; j > 0; j-- {
		choose := 1
		for i := j - 1; i >= 0; i-- {
			choose = choose * (i + 1) / (j - i)
			c[i] -= int64(choose) * c[j]
		}
	}
	product := int64(1)
	for _, v := range c {
		if v > 0 {
			product = product * (v % mod) % mod
		}
	}
	return product
}
func main() { fmt.Println(solve(100000000)) }
