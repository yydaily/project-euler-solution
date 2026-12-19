package main

import (
	"fmt"
)

const mod int64 = 1000000007

type box [4]int64

var memo = make(map[box]int64)

func floor4(x int64) int64 {
	if x >= 0 {
		return x / 4
	}
	return -((-x + 3) / 4)
}
func rectangle(x0, x1, y0, y1 int64) int64 {
	key := box{x0, x1, y0, y1}
	if key == (box{}) {
		return 0
	}
	if v, ok := memo[key]; ok {
		return v
	}
	var total int64
	for mask := int64(0); mask < 16; mask++ {
		i, j, k, l := mask&1, (mask>>1)&1, (mask>>2)&1, mask>>3
		// Four low digits contribute u+vi. The next place has weight -4.
		u, v := i-j+2*l, j-2*k+2*l
		a, b := floor4(u-x1+3), floor4(u-x0)
		c, d := floor4(v-y1+3), floor4(v-y0)
		if a > b || c > d {
			continue
		}
		size := (b - a + 1) % mod * ((d - c + 1) % mod) % mod
		total += (i+j+k+l)*size + rectangle(a, b, c, d)
	}
	memo[key] = total % mod
	return total % mod
}
func main() {
	const n = 1000000000000000
	fmt.Println(rectangle(-n, n, -n, n))
}
