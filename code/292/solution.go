package main

import (
	"fmt"
	"math"
	"sort"
)

type edge struct{ x, y, length int }

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func polygons(limit int) int64 {
	half := limit / 2
	dirs := []edge{{1, 0, 1}, {0, 1, 1}}
	for a := 1; a < half; a++ {
		for b := 1; b < half; b++ {
			c := int(math.Sqrt(float64(a*a + b*b)))
			if c <= half && c*c == a*a+b*b && gcd(a, b) == 1 {
				dirs = append(dirs, edge{a, b, c}, edge{-a, b, c})
			}
		}
	}
	sort.Slice(dirs, func(i, j int) bool { return dirs[i].length > dirs[j].length })
	type point struct{ x, y int }
	dp := make([]map[point]int64, limit+1)
	for i := range dp {
		dp[i] = make(map[point]int64)
	}
	dp[0][point{}] = 1
	degenerate := int64(1)
	for _, dir := range dirs {
		degenerate += int64(half / dir.length)
		// Extending in increasing length handles all multiples without copying dp.
		for length := dir.length; length <= limit; length++ {
			rest := limit - length
			for p, ways := range dp[length-dir.length] {
				p.x += dir.x
				p.y += dir.y
				if p.x*p.x+p.y*p.y <= rest*rest {
					dp[length][p] += ways
				}
			}
		}
	}

	// For each displacement, maintain all partners of length at most limit - length.
	remaining := make(map[point]int64)
	for _, row := range dp {
		for p, ways := range row {
			remaining[p] += ways
		}
	}
	total := -degenerate
	for length, row := range dp {
		for p, ways := range row {
			total += ways * remaining[p]
		}
		for p, ways := range dp[limit-length] {
			remaining[p] -= ways
		}
	}
	return total
}

func main() { fmt.Println(polygons(120)) }
