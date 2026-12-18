package main

import "fmt"

func solve(limit int) int64 {
	bound := limit / 2
	composite := make([]bool, bound+1)
	primes := []int{}
	prefix := []int64{0}
	for p := 2; p <= bound; p++ {
		if composite[p] {
			continue
		}
		primes = append(primes, p)
		prefix = append(prefix, prefix[len(prefix)-1]+int64(p))
		if p <= bound/p {
			for j := p * p; j <= bound; j += p {
				composite[j] = true
			}
		}
	}
	var total int64
	end, split := len(primes), len(primes)
	for i, p := range primes {
		if p*p > limit {
			break
		}
		// Both upper bounds decrease as p increases.
		for primes[end-1] > limit/p {
			end--
		}
		for split > i+1 && primes[split-1] > limit/(p*p) {
			split--
		}
		split = max(split, i+1)
		total += int64(p) * (prefix[end] - prefix[split])
		for j := i + 1; j < split; j++ {
			q := int64(primes[j])
			x := int64(p) * q
			for x*q <= int64(limit) {
				x *= q
			}
			best := x
			for x%q == 0 {
				best = max(best, x)
				x *= int64(p)
				if x > int64(limit) {
					x /= q
				}
			}
			total += best
		}
	}
	return total
}
func main() { fmt.Println(solve(10000000)) }
