package main

import "fmt"

func solve(n int) int64 {
	composite := make([]bool, n+1)
	for p := 2; p*p <= n; p++ {
		if !composite[p] {
			for r := p * p; r <= n; r += p {
				composite[r] = true
			}
		}
	}

	// Local counts for a pair of angles, one angle, and two equal angles.
	pairs, single, equal := make([]int32, n+1), make([]int32, n+1), make([]int32, n+1)
	for r := 1; r <= n; r++ {
		pairs[r], single[r], equal[r] = 1, 1, 1
	}
	for p := 5; p <= n; p += 4 {
		if composite[p] {
			continue
		}
		power := int64(p)
		for e := int32(1); power <= int64(n); e++ {
			for r := int(power); r <= n; r += int(power) {
				pairs[r] = pairs[r] / (3*e*(e-1) + 1) * (3*e*(e+1) + 1)
				single[r] = single[r] / (2*e - 1) * (2*e + 1)
				if e%2 == 0 {
					equal[r] = equal[r] / (e - 1) * (e + 1)
				}
			}
			power *= int64(p)
		}
	}
	var sum int64
	for r := 1; r <= n; r++ {
		triangles := (2*pairs[r] - 3*single[r] + 3*equal[r] - 2) / 6
		sum += int64(r) * int64(triangles)
	}
	return sum
}

func main() { fmt.Println(solve(10000000)) }
