package main

import "fmt"

const mod = 600_000_000

func triangle(n int64) int64 {
	n %= 2 * mod
	return n * (n + 1) / 2 % mod
}

func sixPoints(d int64) int64 {
	d %= mod
	return (d*d%mod*d + 5*d + 6) % mod
}

func solve(n int64) int64 {
	t := triangle(n)
	total := (6 + 2*(t*t+5*t+6*n) - 2*sixPoints(n-1)) % mod
	for i := int64(1); i*i <= n; i++ {
		end := n / i
		a, b := triangle(end), triangle(i-1)
		sum := (a - b + mod) % mod
		factor := (4*(a+b) + 12*i*i + 20) % mod
		total = (total + sum*factor + 24*(end-i+1) - sixPoints(2*i)) % mod
	}
	return (total + mod) % mod / 6
}

func main() { fmt.Println(solve(1_000_000_000_000)) }
