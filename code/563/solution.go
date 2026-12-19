package main

import (
	"fmt"
	"slices"
)

func solve(target int, bound int64) int64 {
	sides := []int64{1}
	for _, p := range []int64{2, 3, 5, 7, 11, 13, 17, 19, 23} {
		for i := 0; i < len(sides); i++ {
			if a := p * sides[i]; 10*a <= 11*bound {
				sides = append(sides, a)
			}
		}
	}
	slices.Sort(sides)
	best := make([]int64, target+1)
	var areas []int64
	for hi := bound; hi > 0; hi = hi * 10 / 11 {
		lo := hi * 10 / 11
		areas = areas[:0]
		for i, a := range sides {
			if a > hi {
				break
			}
			if 11*a <= 10*lo {
				continue
			}
			for _, b := range sides[i:] {
				if 10*b > 11*a || a*b > hi*hi {
					break
				}
				if a*b > lo*lo {
					areas = append(areas, a*b)
				}
			}
		}
		slices.Sort(areas)
		for i := len(areas) - 1; i >= 0; {
			end := i
			for i >= 0 && areas[i] == areas[end] {
				i--
			}
			if k := end - i; k <= target {
				best[k] = areas[end]
			}
		}
	}
	var total int64
	for _, v := range best[2:] {
		if v == 0 {
			panic("increase bound")
		}
		total += v
	}
	return total
}
func main() { fmt.Println(solve(100, 50000000)) }
