package main

import (
	"fmt"
	"sort"
)

func solve(target string) int64 {
	order := []byte(target)
	sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })
	var rank int64
	for i, c := range order {
		pos := 0
		for j := 0; target[j] != c; j++ {
			if target[j] < c {
				pos++
			}
		}
		if rank%2 == 0 {
			pos = i - pos
		}
		rank = rank*int64(i+1) + int64(pos)
	}
	return rank
}

func main() {
	fmt.Println(solve("NOWPICKBELFRYMATHS"))
}
