package main

import "fmt"

func solve(limit int) int64 {
	best, rest := make([]int64, limit+1), make([]int64, limit+1)
	for p := 2; p <= limit+1; p++ {
		if best[p-1] != 0 {
			continue
		}
		for j := p - 1; j <= limit; j += p {
			best[j] = int64(p)
		}
	}
	for i := 1; i <= limit; i++ {
		rest[i] = int64(i)*int64(i-1) + 1
	}
	var total int64
	for i := 1; i <= limit; i++ {
		p := rest[i]
		total += max(best[i], p) - 1
		if p == 1 || p > 2*int64(limit) {
			continue
		}
		// The two roots modulo p coincide only for p = 3.
		for _, start := range []int{i + int(p), int(p) + 1 - i} {
			if start <= i {
				continue
			}
			for j := start; j <= limit; j += int(p) {
				best[j] = max(best[j], p)
				for rest[j]%p == 0 {
					rest[j] /= p
				}
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(2000000)) }
