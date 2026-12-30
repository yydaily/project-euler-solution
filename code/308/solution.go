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
	tau := make([]int, limit+1)
	tau[1] = 1
	divisorSum, total := int64(1), int64(0)
	for n := 2; n <= limit; n++ {
		p := spf[n]
		last := n / p
		// Sum of floor(n/d) for d=1..n equals the prefix sum of divisor counts.
		m, choices := last, 2
		for m%p == 0 {
			m /= p
			choices++
		}
		tau[n] = choices * tau[m]
		divisorSum += int64(tau[n])
		// Setup, failed divisors, successful divisor, leftover factors of 7.
		total += int64(3*n-1) + int64(n-1-last)*int64(6*n+2) + int64(4*n+2+last-1)
		if last == 1 {
			total += 2 * (divisorSum - 1)
			target--
			if target == 0 {
				return total
			}
		} else {
			// Count the layers of floor(n/d), whose maximum is p.
			total += 2 * int64(p-1)
			for j := 2; j <= p; j++ {
				total += 2 * int64(n/j)
			}
		}
	}
	panic("Insufficient primes")
}

func main() { fmt.Println(iterations(10001)) }
