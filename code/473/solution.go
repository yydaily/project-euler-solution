package main

import "fmt"

func solve(limit int64) int64 {
	fib := []int64{0, 1}
	for fib[len(fib)-1] <= limit {
		n := len(fib)
		fib = append(fib, fib[n-1]+fib[n-2])
	}
	var extend func(int, int64) int64
	extend = func(last int, value int64) int64 {
		total := value
		// A block uses both positions k and k+3 on the positive side.
		for k := 2; k+5 < len(fib); k += 2 {
			if k <= last+1 {
				continue
			}
			next := value + fib[k-1] + fib[k+5]
			if next > limit {
				break
			}
			total += extend(k+3, next)
		}
		return total
	}
	total := 1 + extend(0, 0)
	if limit >= 2 {
		total += extend(1, 2)
	}
	return total
}

func main() { fmt.Println(solve(10000000000)) }
