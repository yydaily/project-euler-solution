package main

import (
	"fmt"
	"math"
)

func solve(n int) int64 {
	if n < 2 {
		return 0
	}
	limit := min(n, 5*int(math.Sqrt(float64(n)))+1)
	small, large := make([]int64, limit+1), make([]int64, (n/(limit+1)+1)/2)
	for i := 1; i <= limit; i++ {
		x := int64(i)
		small[i] += x*x/8 - (x-1)*(x-1)/8
		for j := 3 * i; j <= limit; j += 2 * i {
			small[j] -= small[i]
		}
		small[i] += small[i-1]
	}
	for h := len(large) - 1; h >= 0; h-- {
		i := 2*h + 1
		t := n / i
		r := int(math.Sqrt(float64(t)))
		total := int64(t) * int64(t) / 8
		for d := 3; d <= r; d += 2 {
			q := t / d
			if q <= limit {
				total -= small[q]
			} else {
				total -= large[i*d/2]
			}
		}
		previous := (t/3 + 1) / 2
		for q := 3; q <= t/(r+1); q++ {
			next := (t/(q+1) + 1) / 2
			total -= int64(previous-next) * small[q]
			previous = next
		}
		large[h] = total
	}
	if n <= limit {
		return 1 + 2*small[n]
	}
	return 1 + 2*large[0]
}
func main() { fmt.Println(solve(1000000000)) }
