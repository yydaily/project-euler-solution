package main

import (
	"fmt"
)

func phi(n int) int {
	v := n
	for p := 2; p*p <= n; p++ {
		if n%p != 0 {
			continue
		}
		v -= v / p
		for n%p == 0 {
			n /= p
		}
	}
	if n > 1 {
		v -= v / n
	}
	return v
}

func solve() int {
	speeds := []int{0, 11, 719}
	denominators := make(map[int]bool)
	for _, a := range speeds {
		for _, b := range speeds {
			if a == b {
				continue
			}
			x, y := b-a, 730-2*a-b
			det := 719*x - 11*y
			if det < 0 {
				det = -det
			}
			for d := 1; d*d <= det; d++ {
				if det%d != 0 {
					continue
				}
				for _, q := range []int{d, det / d} {
					if (x-11)%q != 0 || (y-719)%q != 0 {
						denominators[q] = true
					}
				}
			}
		}
	}
	total := 0
	for q := range denominators {
		total += phi(q)
	}
	return total
}

func main() {
	fmt.Println(solve())
}
