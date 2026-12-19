package main

import "fmt"

var cacheG = map[int64]int64{}
var cacheH = map[int64]int64{}

func g(n int64) int64 {
	if v, ok := cacheG[n]; ok {
		return v
	}
	var total int64
	for a := int64(1); a*a*a <= n; a++ {
		q := n / a
		total += 1 + 3*(q/a-a)
		for b := a + 1; b*b <= q; b++ {
			total += 3 + 6*(q/b-b)
		}
	}
	for d := int64(2); d*d <= n; d++ {
		total -= g(n / (d * d))
	}
	cacheG[n] = total
	return total
}

func prefix(n int64) int64 {
	if n%3 == 1 {
		return 1
	}
	return 0
}

func h(n int64) int64 {
	if v, ok := cacheH[n]; ok {
		return v
	}
	var total int64
	for a := int64(1); a*a*a <= n; a++ {
		if a%3 == 0 {
			continue
		}
		x := 2*prefix(a) - 1
		q := n / a
		for b := a; b*b <= q; b++ {
			if b%3 == 0 {
				continue
			}
			y := 2*prefix(b) - 1
			top := q / b
			count := top - top/3 - b + b/3
			balance := prefix(top) - prefix(b)
			if a == b {
				total += 1 + count + 2*x*balance
			} else {
				total += 1 + 2*x*y + 2*(x*y*count+(x+y)*balance)
			}
		}
	}
	for d := int64(2); d*d <= n; d++ {
		if d%3 != 0 {
			total -= h(n / (d * d))
		}
	}
	cacheH[n] = total
	return total
}

func four(n int64) int64 {
	if n == 0 {
		return 0
	}
	return 3*g(n) - g(n/2) - four(n/2)
}

func two(n int64) int64 {
	if n == 0 {
		return 0
	}
	return 2*g(n) - two(n/2)
}

func twelve(n int64) int64 {
	if n == 0 {
		return 0
	}
	return 2*four(n) - twelve(n/3)
}

func restricted(n int64) int64 {
	if n == 0 {
		return 0
	}
	return four(n) - 2*four(n/3) + four(n/9) - restricted(n/3)
}

func main() {
	const n = 1000000000
	fmt.Println(two(n) + twelve(n) + four(n/3) + (restricted(n)-h(n))/2)
}
