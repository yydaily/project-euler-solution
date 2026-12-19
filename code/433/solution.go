package main

import "fmt"

// Sum floor((a*i+b)/m) over 0 <= i < n.
func floorSum(n, m, a, b int64) int64 {
	var result int64
	for {
		result += a/m*n*(n-1)/2 + b/m*n
		a %= m
		b %= m
		y := a*n + b
		if y < m {
			return result
		}
		n, b = y/m, y%m
		m, a = a, m
	}
}

func count(x int64) int64 {
	var result int64
	for a := int64(2); a*a <= x; a++ {
		for b := int64(1); b < a; b++ {
			full := x / (a + b)
			if full < a-1 {
				full = a - 1
			}
			ways := (full-a+1)*(full+a-2)/2 + floorSum(x/a-full, b, a, x%a)
			diagonal := (x - a*a) / b
			if diagonal > a-1 {
				diagonal = a - 1
			}
			result += 2*ways - diagonal
		}
	}
	return result
}

func main() {
	const n, limit = 5000000, 5000000 / 5
	mu := make([]int64, limit+1)
	mu[1] = 1
	for i := 1; i <= limit; i++ {
		for j := 2 * i; j <= limit; j += i {
			mu[j] -= mu[i]
		}
	}
	var pairs int64
	for d := 1; d <= limit; {
		x := n / d
		end := n / x
		var weight int64
		for ; d <= end; d++ {
			weight += mu[d]
		}
		if weight != 0 {
			pairs += weight * count(int64(x))
		}
	}
	lower := n*(n+1)/2 + (n-1)*(n-1)/4 + 2*pairs
	fmt.Println(2*lower - n + n*(n-1)/2)
}
