package main

import (
	"fmt"
	"math"
	"sort"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func inverse(a, d int64) int64 {
	r, x, y := d, int64(1), int64(0)
	for r != 0 {
		q := a / r
		a, r = r, a%r
		x, y = y, x-q*y
	}
	return (x%d + d) % d
}

func pairs(size int64) int64 { return size * (size + 1) / 2 }

func solve(limit int) int64 {
	bound := 4 * int64(limit) * int64(limit)
	// Chords of equal squared length give nested radius sets.
	lower := make(map[int64]int64)
	for a := 1; a*a <= 8*limit; a += 2 {
		for b := 1; b <= a; b += 2 {
			if gcd(a, b) != 1 {
				continue
			}
			d := int64(a*a + b*b)
			z := int64(b) * inverse(int64(a), d) % d
			first := (z*(d-z)-1)/d | 1
			if d*(first*first+1) <= bound && (lower[d] == 0 || first < lower[d]) {
				lower[d] = first
			}
		}
	}
	var total int64
	shared := make(map[int64][]int64)
	for d, first := range lower {
		last := int64(math.Sqrt(float64(bound/d - 1)))
		total += pairs((last-first)/2 + 1)
	}

	// Equal radii belong to the same interval. Keep only its first occurrences.
	seen := make(map[int64]int64)
	for start := 0; start < limit; start += 2048 {
		end := int64(min(limit, start+2048))
		capacity := 4 * end * end
		clear(seen)
		for d, first := range lower {
			if d*(first*first+1) > capacity {
				continue
			}
			last := int64(math.Sqrt(float64(capacity/d - 1)))
			for k := first; k <= last; k += 2 {
				square := d * (k*k + 1) / 4
				if previous, ok := seen[square]; ok {
					if len(shared[square]) == 0 {
						shared[square] = []int64{previous}
					}
					shared[square] = append(shared[square], d)
				} else {
					seen[square] = d
				}
			}
			lower[d] = (last + 1) | 1 // First odd parameter not yet visited.
		}
	}
	// Each new radius in a t-element intersection adds t pairs.
	intersections := make(map[string]int64)
	for _, group := range shared {
		sort.Slice(group, func(i, j int) bool { return group[i] < group[j] })
		for mask := 1; mask < 1<<len(group); mask++ {
			if mask&(mask-1) == 0 {
				continue
			}
			var subset []int64
			for i, d := range group {
				if mask&(1<<i) != 0 {
					subset = append(subset, d)
				}
			}
			key := fmt.Sprint(subset)
			intersections[key]++
			if len(subset)%2 == 1 {
				total += intersections[key]
			} else {
				total -= intersections[key]
			}
		}
	}
	return total
}

func main() { fmt.Println(solve(100000)) }
