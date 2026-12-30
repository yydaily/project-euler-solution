package main

import (
	"fmt"
	"math"
)

const mod int64 = 1000000000
const cutoff = 500000

func power(a, n, m int64) int64 {
	result := int64(1)
	for n > 0 {
		if n%2 == 1 {
			result = result * a % m
		}
		a = a * a % m
		n /= 2
	}
	return result
}

func solve(limit int64) int64 {
	prefix := make([]int64, cutoff+1)
	two, three := int64(1), int64(1)
	for i := 1; i <= cutoff; i++ {
		two = two * 2 % mod
		three = three * 3 % mod
		fresh := ((prefix[i]+three-two)%mod + mod) % mod
		for j := i + i; j <= cutoff; j += i {
			prefix[j] -= fresh
		}
		prefix[i] = (prefix[i-1] + fresh) % mod
	}

	memo := make(map[int64]int64)
	var total func(int64) int64
	total = func(n int64) int64 {
		if n <= cutoff {
			return prefix[n]
		}
		if v, ok := memo[n]; ok {
			return v
		}
		// Divide the odd-base geometric sum before reducing modulo mod.
		result := (power(3, n+1, 2*mod)+1)/2 - power(2, n+1, mod)
		// For k > root, count multiples of d by floor(n/d) - root.
		root := int64(math.Sqrt(float64(n)))
		result -= n - root // d = 1, U(1) = 1.
		previous := int64(1)
		for d := int64(2); d <= root; d++ {
			q := n / d
			current := total(d)
			result = (result - total(q) - (q-root)*(current-previous)) % mod
			previous = current
		}
		result = (result + mod) % mod
		memo[n] = result
		return result
	}
	return total(limit)
}

func main() { fmt.Println(solve(10000000000)) }
