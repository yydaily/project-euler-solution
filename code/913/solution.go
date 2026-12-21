package main

import (
	"fmt"
)

func power(a, e, m int64) int64 {
	value := int64(1)
	a %= m
	for e > 0 {
		if e%2 == 1 {
			value = value * a % m
		}
		a = a * a % m
		e /= 2
	}
	return value
}

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func orderOf(a, q, phi int64) int64 {
	order, x := phi, phi
	for p := int64(2); p*p <= x; p++ {
		if x%p != 0 {
			continue
		}
		for x%p == 0 {
			x /= p
		}
		for order%p == 0 && power(a, order/p, q) == 1 {
			order /= p
		}
	}
	if x > 1 && power(a, order/x, q) == 1 {
		order /= x
	}
	return order
}

type cycle struct{ length, count int64 }

func swaps(rows, x int64) int64 {
	powers := map[int64]int{}
	for _, part := range []int64{x - 1, x + 1, x*x + 1} {
		for p := int64(2); p*p <= part; p++ {
			for part%p == 0 {
				powers[p]++
				part /= p
			}
		}
		if part > 1 {
			powers[part]++
		}
	}
	cycles := []cycle{{1, 1}}
	for p, e := range powers {
		q := int64(1)
		old := len(cycles)
		for k := 1; k <= e; k++ {
			q *= p
			phi := q - q/p
			order := orderOf(rows, q, phi)
			for _, a := range cycles[:old] {
				g := gcd(a.length, order)
				cycles = append(cycles, cycle{a.length / g * order, a.count * (phi / order) * g})
			}
		}
	}
	result := x*x*x*x - 1
	for _, a := range cycles {
		result -= a.count
	}
	return result
}

func solve() int64 {
	var sum int64
	for n := int64(2); n <= 100; n++ {
		for m := n; m <= 100; m++ {
			sum += swaps(n*n*n*n, n*m)
		}
	}
	return sum
}

func main() {
	fmt.Println(solve())
}
