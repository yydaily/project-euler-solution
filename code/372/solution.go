package main

import (
	"fmt"
	"math"
)

func isqrt(x int64) int64 {
	r := int64(math.Sqrt(float64(x)))
	for r*r > x {
		r--
	}
	for (r+1)*(r+1) <= x {
		r++
	}
	return r
}

func floorSum(n, k, root, low int64) int64 {
	if root*root == k {
		return root * (n - low) * (n + low + 1) / 2
	}
	// The current slope is (sqrt(k) + a) / b.
	var a, result int64
	b, sign := int64(1), int64(1)
	// Both endpoints share the same slope. Equal endpoints cancel.
	for n > low {
		q := (root + a) / b
		c := q*b - a
		m := (isqrt(k*n*n) - c*n) / b
		lower := (isqrt(k*low*low) - c*low) / b
		result += sign * (q*(n-low)*(n+low+1)/2 + n*m - low*lower)
		n, low = m, lower
		a, b, sign = c, (k-c*c)/b, -sign
	}
	return result
}

func countPoints(low, high int64) int64 {
	var total int64
	for k := int64(1); k <= high*high/((low+1)*(low+1)); k++ {
		last, root := isqrt(high*high/k), isqrt(k)
		points := (last - low) * high
		if root*root == k {
			points += last - low
		}
		points -= floorSum(last, k, root, low)
		if k%2 == 1 {
			total += points
		} else {
			total -= points
		}
	}
	return total
}

func main() { fmt.Println(countPoints(2000000, 1000000000)) }
