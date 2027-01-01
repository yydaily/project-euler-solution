package main

import "fmt"

func solve(limit int64) int64 {
	var primes []int64
	var offsets [][][]int64
	bound := limit
	for p := int64(2); p <= 200; p++ {
		prime, step := true, int64(1)
		for _, q := range primes {
			if p%q == 0 {
				prime = false
				break
			}
			step = step * q % p
		}
		if !prime {
			continue
		}
		primes = append(primes, p)
		if bound < 0 {
			continue
		}
		rows := make([][]int64, p)
		for a := int64(0); a < p; a++ {
			for j := int64(0); j < p; j++ {
				if (a+j*step)%p%7 == 0 {
					rows[a] = append(rows[a], j)
				}
			}
		}
		offsets = append(offsets, rows)
		if bound < p {
			bound = -1
		} else {
			bound = (bound + p - 1) / p
		}
	}
	var visit func(int64, int64, int64, int) int64
	visit = func(first, step, count int64, i int) int64 {
		p := primes[i]
		total := count * p
		for _, offset := range offsets[i][first%p] {
			if offset >= count {
				break
			}
			x := first + step*offset
			if count < p {
				// At most one survivor at each offset.
				j := i + 1
				for x%primes[j]%7 == 0 {
					j++
				}
				total += primes[j] - p
			} else {
				size := (count-1-offset)/p + 1
				total += visit(x, step*p, size, i+1) - p*size
			}
		}
		return total
	}
	return visit(1, 1, limit, 0)
}

func main() { fmt.Println(solve(100000000000000000)) }
