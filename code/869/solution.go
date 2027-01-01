package main

import (
	"fmt"
)

func solve(n int) string {
	size := (n + 1) / 2
	prime := make([]uint8, size)
	for i := 1; i < size; i++ {
		prime[i] = 1
	}
	for p := 3; p*p <= n; p += 2 {
		if prime[p/2] == 1 {
			for j := p * p / 2; j < size; j += p {
				prime[j] = 0
			}
		}
	}
	// Store 2*frequency - original prime flag, initially the flag itself.
	var wide []int32
	half := 1
	for 2*half < size {
		half *= 2
	}
	score := int64(1) // The final bit of 2 is certain.
	for level := 0; half > 0; level++ {
		if level == 5 {
			wide = make([]int32, 2*half)
			for i := range wide {
				wide[i] = int32(prime[i])
			}
		}
		for i := 0; i < half; i++ {
			var left, right int32
			if level < 5 {
				left = int32(prime[i])
				if i+half < size {
					right = int32(prime[i+half])
				}
			} else {
				left, right = wide[i], wide[i+half]
			}
			ones := (right + 1) / 2
			score += int64(max(left/2, ones))
			if level < 5 {
				prime[i] += uint8(2 * ones)
			} else {
				wide[i] += 2 * ones
			}
		}
		half /= 2
	}
	odd := int32(prime[0]) / 2
	if wide != nil {
		odd = wide[0] / 2
	}
	score += int64(odd)
	return fmt.Sprintf("%.8f", float64(score)/float64(odd+1))
}

func main() {
	fmt.Println(solve(100000000))
}
