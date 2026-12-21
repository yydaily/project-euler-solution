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

func residue(a, b, c, d, mod int) int {
	table, out, temp := make([]int32, mod), make([]int32, mod), make([]int32, mod)
	for x := range table {
		table[x] = int32(power(int64(x), int64(c), int64(mod)) * int64(x+1) % int64(mod))
	}
	for layer := 0; layer <= a; layer++ {
		for x := range out {
			out[x] = int32(int64(x) * int64(table[x]) % int64(mod))
		}
		repeats := b
		if layer == 0 {
			repeats++
		}
		for repeats != 0 {
			if repeats%2 != 0 {
				for x := range out {
					out[x] = table[out[x]]
				}
			}
			repeats /= 2
			if repeats != 0 {
				for x := range temp {
					temp[x] = table[table[x]]
				}
				table, temp = temp, table
			}
		}
		table, out = out, table
	}
	return int(table[d%mod])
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
