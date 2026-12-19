package main

import "fmt"

const n = 90

var mod [n + 1]int64
var memo [118098]int64

func prefix(x int64) []int64 {
	path := make([]int64, 0, n)
	for x&(x-1) != 0 {
		if len(path) == n {
			return nil
		}
		path = append(path, x)
		if x%2 == 0 {
			x /= 2
		} else {
			x = 3*x + 1
		}
	}
	return path
}
func reversedPair(path []int64) bool {
	num, den := int64(1), int64(1)
	for i := 1; i < len(path); i++ {
		if path[i-1]%2 == 1 {
			num *= 3
		} else if den < 1<<60 {
			den *= 2
		}
		// 35 odd steps leave at most 54 even steps.
		if num > 1<<54 {
			return false
		}
		if num < den && path[i] > path[0] {
			return true
		}
	}
	return false
}
func ancestors(x int64, steps int) int64 {
	if steps == 0 || x%3 == 0 {
		return 1
	}
	// Cache at one depth, where the residue table is small.
	if steps == 20 && memo[x] != 0 {
		return memo[x]
	}
	m := mod[steps-1]
	total := ancestors(2*x%m, steps-1)
	if x%6 == 4 {
		total += ancestors((x-1)/3%m, steps-1)
	}
	if steps == 20 {
		memo[x] = total
	}
	return total
}
func main() {
	a, b := int64(0), int64(1)
	for i := 0; i < n; i++ {
		a, b = b, a+b
	}
	mod[0] = 2
	for i := 1; i <= 75; i++ {
		mod[i] = mod[i-1]
		if i%2 == 1 {
			mod[i] *= 3
		}
	}
	// Every reversal must visit a value below 400.
	var bound int64
	for i := int64(3); i < 400; i++ {
		for _, x := range prefix(i) {
			bound = max(bound, x)
		}
	}
	bad := make([]bool, bound+1)
	for i := int64(3); i <= bound; i++ {
		bad[i] = reversedPair(prefix(i))
	}
	for i := int64(3); i <= bound; i++ {
		if !bad[i] {
			continue
		}
		path := prefix(i)
		last := true
		for _, x := range path[1:] {
			if x <= bound && bad[x] {
				last = false
				break
			}
		}
		if last {
			a += ancestors(i, n-len(path))
		}
	}
	fmt.Println(a)
}
