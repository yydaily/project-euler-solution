package main

import (
	"fmt"
)

const mod = 998244353

func add(x, y int32) int32 {
	s := x + y
	if s >= mod {
		s -= mod
	}
	return s
}

func solve(n int) int32 {
	// Powers of two: track the parity of the multiplicity at zero.
	even, odd, f := make([]int32, n+1), make([]int32, n+1), make([]int32, n+1)
	even[0] = 1
	for w := 2; w <= n; w *= 2 {
		for i := w; i <= n; i++ {
			even[i] = add(even[i], odd[i-w])
			odd[i] = add(odd[i], even[i-w])
		}
	}
	f[0] = 1
	for i := 1; i <= n; i++ {
		f[i] = add(even[i], odd[i-1])
	}
	for w := 1; w <= 2; w++ {
		for i := w; i <= n; i++ {
			f[i] = add(f[i], f[i-w])
		}
	}
	limit := 8 * n
	phi := make([]int, limit+1)
	for i := 1; i <= limit; i++ {
		phi[i] = i
	}
	for p := 2; p <= limit; p++ {
		if phi[p] != p {
			continue
		}
		for j := p; j <= limit; j += p {
			phi[j] -= phi[j] / p
		}
	}
	for m := 3; m <= limit; m += 2 {
		for w := phi[m] / 2; w <= n; w *= 2 {
			for i := w; i <= n; i++ {
				f[i] = add(f[i], f[i-w])
			}
		}
	}
	return f[n]
}

func main() {
	fmt.Println(solve(10000))
}
