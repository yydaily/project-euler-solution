package main

import (
	"fmt"
)

func power(x, exponent, mod int64) int64 {
	value := int64(1)
	for exponent != 0 {
		if exponent%2 != 0 {
			value = value * x % mod
		}
		x = x * x % mod
		exponent /= 2
	}
	return value
}

type entry struct {
	value, slope int64
}

func compose(outer []entry, inner entry, mod int64) entry {
	width := int64(len(outer))
	r := inner.value % width
	f := outer[r]
	return entry{(f.value + (inner.value-r)*f.slope) % mod, inner.slope * f.slope % (mod / width)}
}

func residue(a, b, c, d, mod int) int {
	// width divides mod, and width squared is a multiple of mod.
	width := mod
	if mod == 512 {
		width = 32
	} else if mod == 1953125 {
		width = 3125
	}
	m, period := int64(mod), int64(mod/width)
	table, out, temp := make([]entry, width), make([]entry, width), make([]entry, width)
	for i := range table {
		x := int64(i)
		prev, p := int64(0), int64(1)
		if c > 0 {
			prev = power(x, int64(c-1), m)
			p = prev * x % m
		}
		table[i] = entry{p * (x + 1) % m, (p + int64(c)*prev%m*(x+1)) % period}
	}
	for layer := 0; layer <= a; layer++ {
		for i, f := range table {
			x := int64(i)
			out[i] = entry{x * f.value % m, (f.value + x*f.slope) % period}
		}
		repeats := b
		if layer == 0 {
			repeats++
		}
		for repeats != 0 {
			if repeats%2 != 0 {
				for i, f := range out {
					out[i] = compose(table, f, m)
				}
			}
			repeats /= 2
			if repeats != 0 {
				for i, f := range table {
					temp[i] = compose(table, f, m)
				}
				table, temp = temp, table
			}
		}
		table, out = out, table
	}
	return int(compose(table, entry{int64(d % mod), 1}, m).value)
}

func solve() int {
	a := residue(12, 345678, 9012345, 678, 512)
	b := residue(12, 345678, 9012345, 678, 1953125)
	for b%512 != a {
		b += 1953125
	}
	return (b + 90) % 1000000000
}

func main() {
	fmt.Println(solve())
}
