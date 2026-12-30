package main

import (
	"fmt"
)

const mod int64 = 1000000007

func power(x int64, k int) int64 {
	result := int64(1)
	x = (x + mod) % mod
	for ; k > 0; k >>= 1 {
		if k&1 != 0 {
			result = result * x % mod
		}
		x = x * x % mod
	}
	return result
}
func walsh(values []int64) {
	for step := 1; step < len(values); step *= 2 {
		for i := 0; i < len(values); i += 2 * step {
			for j := i; j < i+step; j++ {
				x, y := values[j], values[j+step]
				values[j], values[j+step] = x+y, x-y
			}
		}
	}
}

func solve(n, k int) int64 {
	width := 2
	for width*width < n {
		width *= 2
	}
	first := make([]int64, width)
	first[0] = int64((n - 1) / 2)
	composite := make([]bool, n/2)
	index := 1
	for p := 3; p < n; p += 2 {
		if composite[p/2] {
			continue
		}
		index++
		if int64(p)*int64(p) >= int64(n) {
			continue
		}
		// A composite odd pile always belongs to the first row.
		for i := p * p / 2; i < len(composite); i += p {
			if !composite[i] {
				composite[i] = true
				first[index]++
			}
		}
	}
	for j := 1; j < width && j <= index; j++ {
		first[j]++
	} // pile 1 and the odd primes

	rows := 1
	for rows*width <= index {
		rows *= 2
	}
	walsh(first)
	var total int64
	if rows == 1 {
		for _, x := range first {
			total += power(x, k)
		}
	} else {
		last, used := index/width, index%width+1
		column := make([]int64, rows)
		column[0] = first[0]
		for i := 1; i < last; i++ {
			column[i] = int64(width)
		}
		column[last] = int64(used)
		walsh(column)
		for _, x := range column {
			total += power(x, k)
		}

		// In every other column only the first and last occupied rows contribute.
		tail := make([]int64, width)
		for i := 0; i < used; i++ {
			tail[i] = 1
		}
		walsh(tail)
		for j := 1; j < width; j++ {
			total += int64(rows/2) * (power(first[j]+tail[j], k) + power(first[j]-tail[j], k))
		}
	}
	return total % mod * power(int64(rows*width), int(mod)-2) % mod
}

func main() { fmt.Println(solve(10000000, 10000000)) }
