package main

import "fmt"

func iterations(target int) int64 {
	limit := 128
	var spf []int
	for {
		spf = make([]int, limit+1)
		for i := 2; i <= limit; i++ {
			spf[i] = i
		}
		primes := 0
		for p := 2; p <= limit; p++ {
			if spf[p] != p {
				continue
			}
			primes++
			if p <= limit/p {
				for j := p * p; j <= limit; j += p {
					if spf[j] == j {
						spf[j] = p
					}
				}
			}
		}
		if primes >= target {
			break
		}
		limit *= 2
	}
	var total int64
	for n := 2; n <= limit; n++ {
		last := n / spf[n]
		// Setup, failed divisors, successful divisor, leftover factors of 7.
		total += int64(3*n-1) + int64(n-1-last)*int64(6*n+2) + int64(4*n+2+last-1)
		// Group equal values of floor(n/d) for the remaining cost.
		for d := last; d < n; {
			q := n / d
			end := min(n-1, n/q)
			total += 2 * int64(q) * int64(end-d+1)
			d = end + 1
		}
		if last == 1 {
			target--
			if target == 0 {
				return total
			}
		}
	}
	panic("Insufficient primes")
}

func main() { fmt.Println(iterations(10001)) }
