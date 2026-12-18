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
	dp := map[edge]int64{{}: 1}
	degenerate := int64(1)
	for _, dir := range dirs {
		degenerate += int64(half / dir.length)
		next := make(map[edge]int64, len(dp))
		for state, ways := range dp {
			next[state] += ways
			for {
				state.x += dir.x
				state.y += dir.y
				state.length += dir.length
				rest := limit - state.length
				if rest < 0 || state.x*state.x+state.y*state.y > rest*rest {
					break
				}
				next[state] += ways
			}
		}
		dp = next
	}
	// The other half, after negation, must have the same displacement.
	total := -degenerate
	for state, ways := range dp {
		for i := 0; i+state.length <= limit; i++ {
			total += ways * dp[edge{state.x, state.y, i}]
		}
	}
	return total
}

func main() { fmt.Println(polygons(120)) }
