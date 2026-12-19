package main

import "fmt"

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func count(n int64, divisors []int64) int64 {
	coeff := map[int64]int64{1: 1}
	for _, d := range divisors {
		change := make(map[int64]int64)
		for k, c := range coeff {
			m := k / gcd(k, d) * d
			if m <= n {
				change[m] -= c
			}
		}
		for k, c := range change {
			coeff[k] += c
			if coeff[k] == 0 {
				delete(coeff, k)
			}
		}
	}
	var result int64
	for k, c := range coeff {
		result += c * (n / k)
	}
	return result
}

func solve(rows, n int64) int64 {
	cache := make(map[string]int64)
	var total int64
	for i := int64(1); i <= rows; i++ {
		// Only the last row containing each product counts it.
		used := make([]bool, rows+1)
		for j := i + 1; j <= rows; j++ {
			used[j/gcd(i, j)] = true
		}
		var keep []int64
		for d := int64(2); d <= rows; d++ {
			if !used[d] {
				continue
			}
			keep = append(keep, d)
			for k := 2 * d; k <= rows; k += d {
				used[k] = false
			}
		}
		key := fmt.Sprint(keep)
		if _, ok := cache[key]; !ok {
			cache[key] = count(n, keep)
		}
		total += cache[key]
	}
	return total
}

func main() { fmt.Println(solve(64, 10000000000000000)) }
