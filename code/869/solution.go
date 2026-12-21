package main

import (
	"fmt"
)

func solve(n int) string {
	size := (n + 1) / 2
	prime := make([]int32, size)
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
	freq := append([]int32(nil), prime...)
	half := 1
	for 2*half < size {
		half *= 2
	}
	score := int64(1) // The final bit of 2 is certain.
	for ; half > 0; half /= 2 {
		for i := 0; i < half; i++ {
			var ones int32
			if i+half < size {
				ones = freq[i+half]
			}
			zeros := freq[i] - prime[i]
			score += int64(max(zeros, ones))
			freq[i] += ones
		}
	}
	score += int64(freq[0])
	return fmt.Sprintf("%.8f", float64(score)/float64(freq[0]+1))
}

func main() {
	fmt.Println(solve(100000000))
}
