package main

import "fmt"

func countGrids(limit int) int64 {
	composite := make([]bool, limit)
	for p := 3; p*p < limit; p += 2 {
		if composite[p] {
			continue
		}
		for j := p * p; j < limit; j += 2 * p {
			composite[j] = true
		}
	}
	var total int64
	if limit > 3 {
		total = 2
	} // 2 by 3 and 3 by 2
	for p := 5; p < limit; p += 2 {
		if !composite[p] {
			total += (int64(p)*int64(p) - 1) / 12
		}
	}
	return total
}

func main() { fmt.Println(countGrids(1000000)) }
