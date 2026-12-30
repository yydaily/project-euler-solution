package main

import (
	"fmt"
	"math"
)

func solve(n int) int64 {
	if n < 2 {
		return 0
	}
	root := int(math.Sqrt(float64(n)))
	cost := make([][28]int, root+1)
	primes := []int{1}
	count := make([]int, root+1)
	small, large := make([]int64, root+1), make([]int64, root+1)
	for i := 1; i <= root; i++ {
		x := int64(n / i)
		small[i] = int64(i)*int64(i+1)/2 - 1
		large[i] = x*(x+1)/2 - 1
	}
	for p := 2; p <= root; p++ {
		count[p] = count[p-1]
		if small[p] == small[p-1] {
			continue
		}
		primes = append(primes, p)
		count[p]++
		// Sieve prime sums at all small arguments and all quotients n/i.
		base := small[p-1]
		end := min(root, n/(p*p))
		for i := 1; i <= end; i++ {
			j := i * p
			var s int64
			if j <= root {
				s = large[j]
			} else {
				s = small[n/j]
			}
			large[i] -= int64(p) * (s - base)
		}
		for i := root; i >= p*p; i-- {
			small[i] -= int64(p) * (small[i/p] - base)
		}
		power, e := 1, 0
		// The factorial gains 1+v_p(j) copies of p at j*p.
		for j := 1; power <= n/p; j++ {
			t := j
			for power <= n/p {
				power *= p
				e++
				cost[p][e] = j * p
				if t%p != 0 {
					break
				}
				t /= p
			}
		}
	}

	var subtotal func(int, int, int) int64
	subtotal = func(x, need, start int) int64 {
		total := int64(need)
		last := primes[start-1]
		if x <= last {
			return total
		}
		r := int(math.Sqrt(float64(x)))
		// A prime above sqrt(x) is necessarily the final factor.
		low := max(last, r)
		mid := min(x, max(low, need))
		var sx int64
		if x <= root {
			sx = small[x]
		} else {
			sx = large[n/x]
		}
		total += sx - small[mid] + int64(need)*int64(count[mid]-count[low])
		for i := start; i < len(primes) && primes[i] <= r; i++ {
			p, e := primes[i], 1
			for q := x / p; q > 0; q /= p {
				total += subtotal(q, max(need, cost[p][e]), i+1)
				e++
			}
		}
		return total
	}
	return subtotal(n, 0, 1)
}
func main() { fmt.Println(solve(100000000)) }
