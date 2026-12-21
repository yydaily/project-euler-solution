package main

import (
	"fmt"
)

func solve(n int) int {
	const start, end = 37485, 41653
	var line, snapshot [4096]int
	var count, position [end]int
	x, used, floor, peak := 128, 0, 4096, 0
	origin, initial := 0, 0
	for step := 0; step < end; step++ {
		if step == start {
			snapshot = line
			origin, initial = x, used
		}
		if step >= start && x-1 < floor {
			floor = x - 1
		}
		position[step] = x - 128
		count[step] = -1
		switch {
		case line[x] == 1 && line[x+1] == 1:
			line[x+1] = 0
			used--
			x--
		case line[x] == 1:
			line[x] = 0
			used--
			x += 2
		case line[x+1] == 1:
			line[x+1], line[x] = 0, 1
			x += 2
		default:
			if line[x-1] != 0 {
				return -1
			}
			count[step] = used
			if step >= start && used > peak {
				peak = used
			}
			line[x-1], line[x], line[x+1] = 1, 1, 1
			used += 3
			x -= 2
		}
	}
	shift, gain := x-origin, used-initial
	if shift <= 0 || gain <= 0 {
		return -1
	}
	for i := floor; i < 4096; i++ {
		v := 0
		if i+shift < 4096 {
			v = line[i+shift]
		}
		if snapshot[i] != v {
			return -1
		}
	}
	for i := 0; i < start; i++ {
		if count[i] >= 0 && count[i] >= n-2 {
			return position[i]
		}
	}
	cycles := 0
	if n-2 > peak {
		cycles = (n-3-peak)/gain + 1
	}
	for i := start; i < end; i++ {
		if count[i] >= 0 && count[i]+cycles*gain >= n-2 {
			return position[i] + cycles*shift
		}
	}
	return -1
}

func main() {
	fmt.Println(solve(1000000000000000000))
}
