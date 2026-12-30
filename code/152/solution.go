package main

import "fmt"

func subsetSums(values []int64) []int64 {
	sums := []int64{0}
	for _, value := range values {
		for _, s := range sums {
			sums = append(sums, s+value)
		}
	}
	return sums
}

func candidates(limit int) []int {
	removed := make([]bool, limit+1)
	for p := 2; p <= limit; p++ {
		prime := true
		for d := 2; d*d <= p; d++ {
			if p%d == 0 {
				prime = false
				break
			}
		}
		if !prime {
			continue
		}
		q := p
		for q*p <= limit {
			q *= p
		}
		// Inspect only the highest remaining power of p, with at most 13 multiples.
		for ; q >= 6; q /= p {
			var group []int
			var residues []int64
			for d := q; d <= limit; d += q {
				if removed[d] {
					continue
				}
				group = append(group, d)
				u, inv := d/q, 1
				for u*u*inv%(p*p) != 1 {
					inv++
				}
				residues = append(residues, int64(inv))
			}
			possible := 0
			for mask, s := range subsetSums(residues) {
				if s%int64(p*p) == 0 {
					possible |= mask
				}
			}
			for i, d := range group {
				if possible&(1<<i) == 0 {
					removed[d] = true
				}
			}
			if possible != 0 {
				break
			}
		}
	}
	var numbers []int
	for d := 2; d <= limit; d++ {
		if !removed[d] {
			numbers = append(numbers, d)
		}
	}
	return numbers
}

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	numbers := candidates(80)
	scale := int64(1)
	for _, d := range numbers {
		square := int64(d * d)
		scale = scale / gcd(scale, square) * square
	}
	values := make([]int64, len(numbers))
	var remaining int64
	for i, d := range numbers {
		values[i] = scale / int64(d*d)
		remaining += values[i]
	}
	// Put two extra weights on the side that benefits from pruning.
	mid := (len(values)+1)/2 + 2
	if mid > len(values) {
		mid = len(values)
	}
	needs := []int64{scale / 2}
	for _, value := range values[:mid] {
		remaining -= value
		next := make([]int64, 0, 2*len(needs))
		for _, s := range needs {
			if s <= remaining {
				next = append(next, s)
			}
			if s >= value {
				next = append(next, s-value)
			}
		}
		needs = next
	}
	counts := make(map[int64]int)
	for _, s := range needs {
		counts[s]++
	}
	answer := 0
	for _, s := range subsetSums(values[mid:]) {
		answer += counts[s]
	}
	fmt.Println(answer)
}
