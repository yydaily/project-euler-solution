package main

import "fmt"

func main() {
	const n, mod = 100, 1000000033
	var choose, connected [n + 1][n + 1]int64
	var pow2 [n*n + 1]int64
	pow2[0] = 1
	for i := 1; i <= n*n; i++ {
		pow2[i] = 2 * pow2[i-1] % mod
	}
	for i := 0; i <= n; i++ {
		choose[i][0], choose[i][i] = 1, 1
		for j := 1; j < i; j++ {
			choose[i][j] = (choose[i-1][j] + choose[i-1][j-1]) % mod
		}
	}
	var sum int64
	connected[1][0] = 1
	for m := 1; m <= n; m++ {
		for k := 1; k <= m; k++ {
			value := pow2[m*k]
			for i := 1; i <= m; i++ {
				for j := 0; j <= k; j++ {
					if i == m && j == k {
						continue
					}
					ways := choose[m-1][i-1] * choose[k][j] % mod * connected[i][j] % mod
					value -= ways * pow2[(m-i)*(k-j)] % mod
				}
			}
			r := (value%mod + mod) % mod
			connected[m][k], connected[k][m] = r, r
			sum += r
			if m != k {
				sum += r
			}
		}
	}
	fmt.Println(sum % mod)
}
