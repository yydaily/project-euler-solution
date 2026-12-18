package main

import "fmt"

var ways [48]int64
var memo = make(map[int]int64)

func triangles(n int) int64 {
	if n < 3 {
		return 0
	}
	r := (n - 3) % 12
	q := int64((n - 3) / 12)
	// Each residue class is a cubic. Interpolate by forward differences.
	a, b, c, d := ways[r], ways[r+12], ways[r+24], ways[r+36]
	choose2 := q * (q - 1) / 2
	choose3 := q * (q - 1) * (q - 2) / 6
	return a + (b-a)*q + (c-2*b+a)*choose2 + (d-3*c+3*b-a)*choose3
}

func primitive(n int) int64 {
	if value, ok := memo[n]; ok {
		return value
	}
	total := triangles(n)
	for left := 2; left <= n/3; {
		q := n / left
		right := n / q
		total -= int64(right-left+1) * primitive(q)
		left = right + 1
	}
	memo[n] = total
	return total
}

func main() {
	ways[0] = 1
	for step := 1; step <= 4; step++ {
		for i := step; i < 48; i++ {
			ways[i] += ways[i-step]
		}
	}
	fmt.Println(primitive(10000000))
}
