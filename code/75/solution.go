package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	// Every perimeter is even, so index by half the perimeter.
	const halfLimit = 1500000 / 2
	count := make([]byte, halfLimit+1)
	for m := 2; m*(m+1) <= halfLimit; m++ {
		// Opposite parity and coprimality generate each primitive triple once.
		for n := 1 + m%2; n < m; n += 2 {
			half := m * (m + n)
			if half > halfLimit {
				break
			}
			if gcd(m, n) != 1 {
				continue
			}
			for h := half; h <= halfLimit; h += half {
				if count[h] < 2 {
					count[h]++
				}
			}
		}
	}
	answer := 0
	for _, c := range count {
		if c == 1 {
			answer++
		}
	}
	fmt.Println(answer)
}
