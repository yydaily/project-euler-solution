package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func feasible(u, v int) bool {
	// The B/A spoiled counts are in ratios 5u/(59v), 41u/(90v) and u/v.
	g := gcd(5*u, 59*v)
	a, b := 59*v/g, 5*u/g
	if b > 640 {
		return false
	}
	g = gcd(41*u, 90*v)
	c, d := 90*v/g, 41*u/g
	if d > 3776 {
		return false
	}

	// Combine the three products with ratio u/v into one multiplier z.
	maxZ := 1888/u + 3776/u + 5664/u
	first := 6*v*a - 5*u*b
	fourth := 6*v*c - 5*u*d
	unit := 5*u*u - 6*v*v
	for x := 1; x <= 640/b; x++ {
		for y := 1; y <= 3776/d; y++ {
			sum := first*x + fourth*y
			if sum%unit == 0 && sum/unit >= 3 && sum/unit <= maxZ {
				return true
			}
		}
	}
	return false
}

func main() {
	bestU, bestV := 59, 41 // m = 1
	for v := 1; v <= 1312; v++ {
		for u := 1888; u*bestV > bestU*v; u-- {
			if gcd(u, v) == 1 && feasible(u, v) {
				bestU, bestV = u, v
				break
			}
		}
	}
	g := gcd(41*bestU, 59*bestV)
	fmt.Printf("%d/%d\n", 41*bestU/g, 59*bestV/g)
}
