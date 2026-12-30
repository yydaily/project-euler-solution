package main

import "fmt"

func solve(limit int) int64 {
	ways := make([]byte, limit)
	ways[0] = 1
	for three := 1; three < limit; three *= 3 {
		// Every destination exceeds its source, so read sources in reverse.
		for s := (limit - 1 - three) / 2; s >= 0; s-- {
			if ways[s] == 0 {
				continue
			}
			for sum := three + 2*s; sum < limit; sum *= 2 {
				ways[sum] = min(2, ways[sum]+ways[s])
			}
		}
	}

	composite := make([]bool, limit)
	var total int64
	for p := 2; p < limit; p++ {
		if composite[p] {
			continue
		}
		if ways[p] == 1 {
			total += int64(p)
		}
		if p <= limit/p {
			for j := p * p; j < limit; j += p {
				composite[j] = true
			}
		}
	}
	return total
}

func main() { fmt.Println(solve(1000000)) }
