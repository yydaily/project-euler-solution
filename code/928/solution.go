package main

import (
	"fmt"
)

var choose = [...]int64{1, 4, 6, 4, 1}

func run(length, copies int) int {
	if length >= 3 {
		return length * copies
	}
	return 0
}

func saving(v int) int {
	return max(0, v) + max(0, v-2) + max(0, v-4) + max(0, v-6)
}

func finish(ranks, gap, length, copies, cost int) int64 {
	points := run(length, copies)
	if ranks == 0 {
		if gap+points == 0 {
			return 1
		}
		return 0
	}
	if gap+points > ranks*saving(-cost) {
		return 0
	}
	total := finish(ranks-1, gap+points, 0, 1, cost)
	for x := 1; x <= 4; x++ {
		total += choose[x] * finish(ranks-1, gap+x*(x-1+cost), length+1, copies*x, cost)
	}
	return total
}

func visit(r, gap, length, copies int, f [16]int) int64 {
	if r == 10 {
		return finish(4, gap+2*f[15], length, copies, 2*f[5]-10)
	}
	points := run(length, copies)
	remaining := 4 * saving(10-2*f[5])
	for j := r; j <= 9; j++ {
		remaining += saving(j)
	}
	if gap+points+2*f[15] > remaining {
		return 0
	}
	total := visit(r+1, gap+points, 0, 1, f)
	for x := 1; x <= 4; x++ {
		for s := 15; s >= r; s-- {
			f[s] += f[s-r]
		}
		total += choose[x] * visit(r+1, gap+x*(x-1-r), length+1, copies*x, f)
	}
	return total
}

func solve() int64 { return visit(1, 0, 0, 1, [16]int{1}) - 1 }

func main() {
	fmt.Println(solve())
}
