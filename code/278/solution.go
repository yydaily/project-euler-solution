package main

import "fmt"

func main() {
	var total, singles, pairs, count int64
	for r := int64(2); r < 5000; r++ {
		prime := true
		for d := int64(2); d*d <= r; d++ {
			if r%d == 0 {
				prime = false
				break
			}
		}
		if !prime {
			continue
		}
		// Sum 2*p*q*r - p*q - p*r - q*r over all earlier pairs.
		total += (2*r-1)*pairs - r*(count-1)*singles
		pairs += r * singles
		singles += r
		count++
	}
	fmt.Println(total)
}
