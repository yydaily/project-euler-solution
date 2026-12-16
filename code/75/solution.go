package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	const limit = 1500000
	count := make([]byte, limit+1)
	for m := 2; 2*m*(m+1) <= limit; m++ {
		// Opposite parity and coprimality generate each primitive triple once.
		for n := 1 + m%2; n < m; n += 2 {
			perimeter := 2 * m * (m + n)
			if perimeter > limit {
				break
			}
			if gcd(m, n) != 1 {
				continue
			}
			for length := perimeter; length <= limit; length += perimeter {
				if count[length] < 2 {
					count[length]++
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
