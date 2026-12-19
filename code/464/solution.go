package main

import "fmt"

func step(x, sign int8) int {
	if x == 0 {
		return 0
	}
	if x == sign {
		return 100
	}
	return -99
}

func inversions(mu []int8, sign int8) int64 {
	low, high, sum := 0, 0, 0
	for _, x := range mu {
		sum += step(x, sign)
		low, high = min(low, sum), max(high, sum)
	}
	// Reverse indices to count strictly larger previous prefixes.
	tree := make([]int32, high-low+2)
	var count int64
	sum = 0
	for _, x := range mu {
		sum += step(x, sign)
		index := high - sum + 1
		for i := index - 1; i > 0; i -= i & -i {
			count += int64(tree[i])
		}
		for i := index; i < len(tree); i += i & -i {
			tree[i]++
		}
	}
	return count
}

func solve(n int) int64 {
	mu := make([]int8, n+1)
	composite := make([]bool, n+1)
	for i := 1; i <= n; i++ {
		mu[i] = 1
	}
	for p := 2; p <= n; p++ {
		if composite[p] {
			continue
		}
		for j := p; j <= n; j += p {
			mu[j] *= -1
			if j > p {
				composite[j] = true
			}
		}
		if p <= n/p {
			for j := p * p; j <= n; j += p * p {
				mu[j] = 0
			}
		}
	}
	return int64(n)*int64(n+1)/2 - inversions(mu, 1) - inversions(mu, -1)
}

func main() { fmt.Println(solve(20000000)) }
