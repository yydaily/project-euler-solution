package main

import "fmt"

func solve(limit int) int64 {
	ways := make([]byte, limit)
	ways[0] = 1
	for three := 1; three < limit; three *= 3 {
		next := append([]byte(nil), ways...)
		for value, step := three, 2; value < limit; value, step = value*2, step*2 {
			// Every remaining term has a strictly larger exponent of two.
			for sum, i := value, 0; sum < limit; sum, i = sum+step, i+1 {
				next[sum] = min(2, next[sum]+ways[i])
			}
		}
		ways = next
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
