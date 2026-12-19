package main

import "fmt"

func visit(b, c, delta, bound int64) int64 {
	// Twice the area equals b*c + delta. Children have a larger maximum.
	twice := b*c + delta
	total := twice / 2
	extend := func(x, y, q int64) {
		// z >= x*q, so this test bounds both products before multiplication.
		if x > bound/x/q {
			return
		}
		z := 2*x*q + y
		if z <= (bound-q)/x {
			total += visit(x, z, q, bound)
		}
	}
	plus := twice + b*c
	extend(b, c, plus)
	extend(c, b, plus)
	extend(c, -b, delta)
	return total
}

func solve(limit int64) int64 {
	var answer int64
	for b := int64(2); b*(2*b*b+1) <= 2*limit; b += 2 {
		answer += visit(b, 2*b*b, b, 2*limit)
	}
	return answer
}

func main() { fmt.Println(solve(10_000_000_000)) }
