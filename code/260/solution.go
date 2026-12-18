package main

import "fmt"

func main() {
	const n = 1000
	var pair, fixed, gaps [n + 1][n + 1]bool
	total := 0
	for x := 0; x <= n; x++ {
		for y := x; y <= n; y++ {
			if pair[x][y] {
				continue
			}
			for z := y; z <= n; z++ {
				// Invariants of moves on one, two or three piles.
				if pair[x][z] || pair[y][z] {
					continue
				}
				if fixed[x][z-y] || fixed[y][z-x] || fixed[z][y-x] {
					continue
				}
				if gaps[y-x][z-x] {
					continue
				}
				total += x + y + z
				pair[x][y], pair[x][z], pair[y][z] = true, true, true
				fixed[x][z-y], fixed[y][z-x], fixed[z][y-x] = true, true, true
				gaps[y-x][z-x] = true
				break // Larger z can move to this losing position.
			}
		}
	}
	fmt.Println(total)
}
