package main

import (
	"fmt"
)

const mod int64 = 1000000007

func numerator(n, k, b, power, used int64) int64 {
	if used == k || power >= n {
		product := int64(1)
		for i := int64(1); i <= k; i++ {
			product = product * ((n + i) % mod) % mod
		}
		return product
	}
	return (numerator(n, k, b, power*b, used+1) - numerator(n-power-1, k, b, power*b, used+1)) % mod
}
func count(n, k, b int64) int64 {
	caps, inv := make([]int64, k+1), make([]int64, k+2)
	left, power, m := n, b, int64(0)
	for m < k && power < n {
		caps[m] = power + 1
		m++
		left -= power
		power *= b
	}
	inv[1] = 1
	for j := int64(2); j <= k; j++ {
		inv[j] = mod - mod/j*inv[mod%j]%mod
	}
	if left < 0 {
		value := numerator(n, k, b, b, 0) + mod
		for j := int64(1); j <= k; j++ {
			value = value * inv[j] % mod
		}
		return value % mod
	}

	// Each effective bound removes one degree from the target.
	r := k - m
	caps[m] = left + r
	coeff, row := make([]int64, r+1), make([]int64, r+2)
	coeff[0] = 1
	for i := int64(0); i <= m; i++ {
		offset := int64(0)
		if i < m {
			offset = 1
		}
		row[0] = 1
		for j := int64(1); j <= r+offset; j++ {
			row[j] = row[j-1] * ((caps[i] - j + 1) % mod) % mod * inv[j] % mod
		}
		for j := r; j >= 0; j-- {
			var sum int64
			for h := int64(0); h <= j; h++ {
				sum = (sum + coeff[j-h]*row[h+offset]) % mod
			}
			coeff[j] = sum
		}
	}
	return coeff[r]
}
func solve() int64 {
	total, n := int64(0), int64(1)
	for k := int64(1); k <= 15; k++ {
		n *= 10
		if k >= 10 {
			total += count(n, k, k)
		}
	}
	return total % mod
}
func main() { fmt.Println(solve()) }
