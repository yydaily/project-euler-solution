package main

import (
	"fmt"
	"math"
	"math/bits"
)

var dirs []int
var bad map[int]bool
var chosen [10]int

func compatible(size int) bool {
	last := 1 << (size - 1)
	for mask := 1; mask < last; mask++ {
		count := bits.OnesCount(uint(mask))
		if count < 3 || count%2 == 0 {
			continue
		}
		blocked := 0
		for signs := mask; ; signs = (signs - 1) & mask {
			sum := chosen[size-1]
			for i := 0; i < size-1; i++ {
				bit := 1 << i
				if mask&bit != 0 {
					if signs&bit == 0 {
						sum += chosen[i]
					} else {
						sum -= chosen[i]
					}
				}
			}
			if sum == 0 {
				return false
			}
			if bad[sum] {
				if count+1 < 10 {
					return false
				}
				blocked |= 1 << (bits.OnesCount(uint(signs)) % 2)
				if blocked == 3 {
					return false
				}
			}
			if signs == 0 {
				break
			}
		}
	}
	return true
}

func visit(start, size int) bool {
	if size == 10 {
		return true
	}
	for i := start; i+10-size <= len(dirs); i++ {
		chosen[size] = dirs[i]
		if compatible(size+1) && visit(i+1, size+1) {
			return true
		}
	}
	return false
}
func solve() int {
	for m := 1; m <= 10000; m++ {
		dirs = nil
		for x := 0; x*x <= m; x++ {
			y := int(math.Sqrt(float64(m - x*x)))
			if x*x+y*y != m {
				continue
			}
			dirs = append(dirs, 4096*x+y)
			if x*y != 0 {
				dirs = append(dirs, 4096*x-y)
			}
		}
		if len(dirs) < 10 {
			continue
		}
		bad = map[int]bool{}
		for _, a := range dirs {
			for _, b := range dirs {
				bad[a+b] = true
				bad[a-b] = true
				bad[-a+b] = true
				bad[-a-b] = true
			}
		}
		if visit(0, 0) {
			return m
		}
	}
	return -1
}

func main() {
	fmt.Println(solve())
}
