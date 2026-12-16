package main

import (
	"fmt"
	"strconv"
)

func ring(inner [5]int) string {
	var used [11]bool
	result := ""
	for i, a := range inner {
		b := inner[(i+1)%5]
		outer := 14 - a - b
		if outer < 6 || outer > 10 || used[outer] {
			return ""
		}
		used[outer] = true
		result += strconv.Itoa(outer) + strconv.Itoa(a) + strconv.Itoa(b)
	}
	return result
}

func main() {
	// With minimum outer node 6, every line sums to 14.
	// The larger orientation starts with 6,5,3.
	tail := []int{1, 2, 4}
	best := ""
	for _, x := range tail {
		for _, y := range tail {
			if x == y {
				continue
			}
			z := 1 + 2 + 4 - x - y
			if s := ring([5]int{5, 3, x, y, z}); s > best {
				best = s
			}
		}
	}
	fmt.Println(best)
}
