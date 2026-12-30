package main

import (
	"fmt"
	"math"
)

func divisorSum(n int64, small []int64) int64 {
	if n < int64(len(small)) {
		return small[n]
	}
	root := int64(math.Sqrt(float64(n)))
	for (root+1)*(root+1) <= n {
		root++
	}
	for root*root > n {
		root--
	}
	var total int64
	for i := int64(1); i <= root; i++ {
		total += n / i
	}
	return 2*total - root*root
}
func visit(bound int64, start int, primes, small []int64) int64 {
	result := divisorSum(bound, small)
	for i := start; i < len(primes); i++ {
		p := primes[i]
		if p*p > bound {
			break
		}
		weight := int64(1)
		for q := bound / (p * p); q > 0; q /= p {
			if q < p {
				result += weight * small[q]
				break
			}
			result += weight * visit(q, i+1, primes, small)
			weight *= 2
		}
	}
	return result
}
func solve(n int64) int64 {
	root := int64(math.Sqrt(float64(n)))
	composite := make([]bool, root+1)
	var primes []int64
	for p := int64(2); p <= root; p++ {
		if composite[p] {
			continue
		}
		primes = append(primes, p)
		for j := p * p; j <= root; j += p {
			composite[j] = true
		}
	}
	size := min(root, 1000000)
	small := make([]int64, size+1)
	for i := int64(1); i*i <= size; i++ {
		small[i*i]++
		for j := i*i + i; j <= size; j += i {
			small[j] += 2
		}
	}
	for i := int64(1); i <= size; i++ {
		small[i] += small[i-1]
	}
	return visit(n, 0, primes, small)
}
func main() { fmt.Println(solve(100000000000000)) }
