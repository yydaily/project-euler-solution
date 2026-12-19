package main

import (
	"fmt"
	"math/bits"
)

func solve(n int) int64 {
	// odd[j] counts the divisors of 2*j+1, in complementary pairs.
	odd := make([]uint16, (n+2)/2)
	for i := range odd {
		odd[i] = 2
	}
	odd[0] = 1
	for d := 3; d*d <= n+1; d += 2 {
		for j := d * d / 2; j < len(odd); j += d {
			odd[j] += 2
		}
		odd[d*d/2]--
	}

	// Suffix Fenwick trees for singles and decreasing pairs.
	const size = 1 << 16
	const mod = 1_000_000_000_000_000_000
	singles, pairs := make([]int64, size), make([]int64, size)
	var total int64
	for i := 1; i <= n; i++ {
		k := (i + 1) / 2
		e := bits.TrailingZeros(uint(k))
		count := (e + 1) * int(odd[k>>(e+1)]) * int(odd[i/2])
		var larger, triples int64
		for j := count + 1; j < size; j += j & -j {
			larger += singles[j]
			triples += pairs[j]
		}
		for j := count; j > 0; j -= j & -j {
			singles[j]++
			pairs[j] += larger
		}
		total += triples
		if total >= mod {
			total -= mod
		}
	}
	return total
}

func main() { fmt.Printf("%018d\n", solve(60_000_000)) }
