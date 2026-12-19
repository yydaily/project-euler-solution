package main

import "fmt"

func best(n int) int {
	var maps [][]int
	for d := 0; d <= n+1; d++ {
		block := make([]int, n+1)
		for t := 0; t+d <= n; t++ {
			block[t] = t + d
		}
		for k, left := range maps {
			next := make([]int, n+1)
			for i, t := range block {
				next[i] = left[t]
			}
			maps[k], block = block, next
		}
		same := true
		for _, t := range block {
			if t != block[0] {
				same = false
				break
			}
		}
		if same {
			return block[0]
		}
		maps = append(maps, block)
	}
	panic("terminal gap missing")
}

func main() {
	var sum int64
	for n := 1; n <= 1000; n++ {
		m := int64(best(n))
		sum += m * m * m
	}
	fmt.Println(sum)
}
