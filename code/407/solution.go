package main

import "fmt"

func inverse(a, mod int) int {
	b, x, y := mod, 1, 0
	for b != 0 {
		q := a / b
		a, b = b, a-q*b
		x, y = y, x-q*y
	}
	if a != 1 {
		return 0
	}
	return (x + mod) % mod
}

func solve(limit int) int64 {
	best := make([]int32, limit+1)
	for d := 2; d*d <= limit; d++ {
		end := limit / d
		inv := make([]int, d)
		for r := 1; r < d && r <= end-d; r++ {
			inv[r] = inverse(r, d)
		}
		for m := d + 1; m <= end; m++ {
			x := m * inv[m%d]
			if x == 0 {
				continue
			}
			n := d * m
			best[n] = max(best[n], int32(max(x, n+1-x)))
		}
	}
	var sum int64
	for n := 2; n <= limit; n++ {
		sum += int64(max(1, best[n]))
	}
	return sum
}

func main() { fmt.Println(solve(10_000_000)) }
