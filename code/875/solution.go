package main

import (
	"fmt"
)

const mod int64 = 1001961001

func solve(n int) int64 {
	phi := make([]int32, n+1)
	for i := 1; i <= n; i++ {
		phi[i] = int32(i)
	}
	for p := 2; p <= n; p++ {
		if phi[p] != int32(p) {
			continue
		}
		for i := p; i <= n; i += p {
			phi[i] -= phi[i] / int32(p)
		}
	}
	var sum, powers, m int64
	for d := int64(n); d >= 1; d-- {
		if d%4 == 2 {
			continue
		}
		for m < int64(n)/d {
			m++
			square := m * m % mod
			cube := square * m % mod
			powers = (powers + cube*cube%mod*m) % mod
		}
		factor := int64(phi[d]) * d % mod * d % mod * d % mod
		if d%4 == 0 {
			factor = factor * 16 % mod
		}
		sum = (sum + factor*powers) % mod
	}
	return sum
}

func main() {
	fmt.Println(solve(12345678))
}
