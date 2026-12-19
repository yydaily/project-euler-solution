package main

import (
	"fmt"
)

func prime(n int64) bool {
	if n < 2 || n%2 == 0 {
		return n == 2
	}
	d := n - 1
	for d%2 == 0 {
		d /= 2
	}
	for _, base := range []int64{2, 7, 61} {
		if base%n == 0 {
			continue
		}
		x, a := int64(1), base
		for e := d; e > 0; e >>= 1 {
			if e&1 != 0 {
				x = x * a % n
			}
			a = a * a % n
		}
		if x == 1 {
			continue
		}
		for e := d; e < (n-1)/2 && x != n-1; e *= 2 {
			x = x * x % n
		}
		if x != n-1 {
			return false
		}
	}
	return true
}
func solve(target int) int {
	const limit = 3000000
	bad := make([]bool, limit+1)
	for i := 1; i <= limit; i++ {
		if bad[i] {
			continue
		}
		for _, d := range []int{1, 2, 4, 7, 11, 14, 22, 28, 44, 77, 154, 308} {
			p := d*i + 1
			if 20010%p != 0 && prime(int64(p)) {
				for j := i; j <= limit; j += i {
					bad[j] = true
				}
				break
			}
		}
		if !bad[i] {
			target--
			if target == 0 {
				return 308 * i
			}
		}
	}
	panic("increase sieve bound")
}
func main() { fmt.Println(solve(100000)) }
