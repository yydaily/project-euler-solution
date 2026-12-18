package main

import "fmt"

const mod = 100000000
const colours = 1984

func extensions(bottomEdge bool) int64 {
	// Left endpoints, right endpoints, upper inner, lower inner, centre.
	neighbours := [][]int{{}, {0}, {0}, {2}, {0, 2}, {1, 3}, {4, 5}}
	if bottomEdge {
		neighbours[3] = append(neighbours[3], 1)
	}
	assigned := [7]int{0, 1}
	var visit func(int, int) int64
	visit = func(i, used int) int64 {
		if i == 7 {
			return 1
		}
		blocked := 0
		for _, j := range neighbours[i] {
			blocked |= 1 << assigned[j]
		}
		var total int64
		for c := 0; c < used; c++ {
			if blocked&(1<<c) != 0 {
				continue
			}
			assigned[i] = c
			total += visit(i+1, used)
		}
		// Unused colours are interchangeable until first chosen.
		if used < colours {
			assigned[i] = used
			total += int64(colours-used) * visit(i+1, used+1)
		}
		return total % mod
	}
	return visit(2, 2)
}

func main() {
	const a, b = 25, 75
	// Pascal's rule avoids division modulo a composite number.
	choose := [a + 1]int64{1}
	for i := 1; i <= a+b; i++ {
		for j := a; j > 0; j-- {
			choose[j] = (choose[j] + choose[j-1]) % mod
		}
	}
	total := choose[a] * colours * (colours - 1) % mod
	waysA, waysB := extensions(true), extensions(false)
	for i := 0; i < a; i++ {
		total = total * waysA % mod
	}
	for i := 0; i < b; i++ {
		total = total * waysB % mod
	}
	fmt.Printf("%08d\n", total)
}
