package main

import "fmt"

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func duplicate(side, k, sum, low, high int64) int64 {
	if side >= 0 || k*k%side != 0 {
		return 0
	}
	twice := sum + k*k/side
	if twice%2 == 0 && 2*low <= twice && twice <= 2*high {
		return 1
	}
	return 0
}

func contribution(k, u, v, x int64) int64 {
	p, q := k-u, v-k
	lo := max(-x, q-x)
	hi := p/2 - 1
	if p > 0 {
		hi = (p+1)/2 - 1
	}
	total := 2 * max(0, hi-lo+1)
	low := max(1-(k+u+1)/2, k+v-x)
	high := min((k+v-1)/2, x-k-u)
	total += max(0, high-low+1)
	return total - duplicate(p, k, p+q, lo, hi) - 2*duplicate(q, k, p+q, lo, hi)
}

func solve(limit, x int64) int64 {
	var total int64
	capSum := 2*x + limit
	for a := int64(1); a <= limit && a*a <= capSum; a += 2 {
		for b := int64(1); a*b <= limit && 2*b*b <= capSum; b++ {
			if gcd(a, b) != 1 {
				continue
			}
			u, v, k := a*a, 2*b*b, a*b
			end := min(limit/k, capSum/max(u, v))
			for t := int64(1); t <= end; t++ {
				total += contribution(t*k, t*u, t*v, x)
				total += contribution(t*k, t*v, t*u, x)
			}
		}
	}
	return total
}

func main() { fmt.Println(solve(1_000_000, 1_000_000_000)) }
