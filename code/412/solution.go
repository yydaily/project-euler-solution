package main

import "fmt"

const mod = 76543217

func power(x, e int64) int64 {
	v := int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			v = v * x % mod
		}
		x = x * x % mod
	}
	return v
}

func hooks(rows, cols, shift int64) int64 {
	v := int64(1)
	for d := int64(1); d < rows+cols; d++ {
		count := min(rows, cols, d, rows+cols-d)
		v = v * power(d+shift, count) % mod
	}
	return v
}

func solve(m, n int64) int64 {
	side := m - n
	arm := hooks(side, n, 0)
	denominator := hooks(side, side, 2*n) * arm % mod * arm % mod
	cells := m*m - n*n
	numerator := int64(1)
	if cells < mod/2 {
		for i := int64(2); i <= cells; i++ {
			numerator = numerator * i % mod
		}
	} else {
		numerator = mod - 1
		for i := cells + 1; i < mod; i++ {
			denominator = denominator * i % mod
		}
	}
	return numerator * power(denominator, mod-2) % mod
}

func main() { fmt.Println(solve(10000, 5000)) }
