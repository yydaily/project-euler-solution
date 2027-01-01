package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

func score(target int, numbers []int) int {
	if target <= 0 {
		return 0
	}
	var cost [64]int
	var values [64]map[int]bool
	var order []int
	for m := 1; m < 64; m++ {
		order = append(order, m)
		values[m] = make(map[int]bool)
		for i, v := range numbers {
			if m&(1<<i) != 0 {
				cost[m] += v
			}
			if m == 1<<i {
				values[m][v] = true
			}
		}
	}
	sort.Slice(order, func(i, j int) bool { return cost[order[i]] < cost[order[j]] })
	for _, m := range order {
		out := values[m]
		for a := (m - 1) & m; a > 0; a = (a - 1) & m {
			b := m ^ a
			if a > b {
				continue
			}
			if m == 63 {
				small, other := values[a], values[b]
				if len(small) > len(other) {
					small, other = other, small
				}
				for x := range small {
					if other[target-x] || other[x-target] || other[target+x] ||
						target%x == 0 && other[target/x] ||
						x%target == 0 && other[x/target] ||
						x <= math.MaxInt/target && other[x*target] {
						return cost[m]
					}
				}
				continue
			}
			for x := range values[a] {
				for y := range values[b] {
					hi, lo := x, y
					if hi < lo {
						hi, lo = lo, hi
					}
					out[x+y] = true
					out[x*y] = true
					if hi > lo {
						out[hi-lo] = true
					}
					if hi%lo == 0 {
						out[hi/lo] = true
					}
				}
			}
		}
		if out[target] {
			return cost[m]
		}
	}
	return 0
}

func solve() int64 {
	data, err := os.ReadFile("data")
	if err != nil {
		panic(err)
	}
	const mod = 1005075251
	total, weight := int64(0), int64(1)
	for _, line := range strings.Fields(string(data)) {
		parts := strings.FieldsFunc(line, func(r rune) bool { return r == ':' || r == ',' })
		var row [7]int
		for i, s := range parts {
			row[i], err = strconv.Atoi(s)
			if err != nil {
				panic(err)
			}
		}
		weight = weight * 3 % mod
		total = (total + weight*int64(score(row[0], row[1:]))) % mod
	}
	return total
}

func main() {
	fmt.Println(solve())
}
