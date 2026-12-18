package main

import "fmt"

const dice, sides, top, target = 20, 12, 10, 70

var choose [dice + 1][dice + 1]int64
var memo [sides + 1][top + 1][target + 1]int64
var seen [sides + 1][top + 1][target + 1]bool

func count(face, need, total int) int64 {
	if total < need || total > face*need {
		return 0
	}
	if seen[face][need][total] {
		return memo[face][need][total]
	}
	left := dice - top + need
	var ways int64
	for copies := 0; copies <= left; copies++ {
		if copies < need {
			ways += choose[left][copies] * count(face-1, need-copies, total-copies*face)
		} else if total == face*need {
			// All ties at the cutoff are assigned. Other dice are strictly smaller.
			rest := int64(1)
			for i := copies; i < left; i++ {
				rest *= int64(face - 1)
			}
			ways += choose[left][copies] * rest
		} else {
			break
		}
	}
	seen[face][need][total] = true
	memo[face][need][total] = ways
	return ways
}

func main() {
	for n := 0; n <= dice; n++ {
		choose[n][0], choose[n][n] = 1, 1
		for k := 1; k < n; k++ {
			choose[n][k] = choose[n-1][k-1] + choose[n-1][k]
		}
	}
	fmt.Println(count(sides, top, target))
}
