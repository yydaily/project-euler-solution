package main

import "fmt"

const limit int64 = 1000000000000000

func gcd(x, y int64) int64 {
	for y != 0 {
		x, y = y, x%y
	}
	return x
}

func arrangements(m, n int64) int64 {
	ways, bound := int64(1), limit*m*n
	for k := int64(2); k <= m; k++ {
		choose := int64(1)
		for i := int64(1); i <= n; i++ {
			choose = choose * ((k-1)*n + i) / i
		}
		if ways > bound/choose {
			return bound + 1
		}
		ways *= choose
	}
	return ways
}

func main() {
	var total int64
	for m := int64(2); arrangements(m, 1) <= m*limit; m++ {
		for n := int64(1); arrangements(m, n) <= m*n*limit; n++ {
			// Only rotations by a multiple of m can fix a coloring.
			var fixed int64
			for j := int64(0); j < n; j++ {
				fixed += arrangements(m, gcd(n, j))
			}
			if count := fixed / (m * n); count <= limit {
				total += count
			}
		}
	}
	fmt.Println(total)
}
