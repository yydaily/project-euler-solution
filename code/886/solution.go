package main

import (
	"fmt"
)

const mod = 83456729

type groups struct {
	count, stride, rank []int
	layer               [18][]int
}

func build(count ...int) *groups {
	s := &groups{count: count}
	states := 1
	for _, c := range count {
		s.stride = append(s.stride, states)
		states *= c + 1
	}
	s.rank = make([]int, states)
	for code := 0; code < states; code++ {
		used := 0
		for g, c := range count {
			used += code / s.stride[g] % (c + 1)
		}
		s.rank[code] = len(s.layer[used])
		s.layer[used] = append(s.layer[used], code)
	}
	return s
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func solve() int {
	sets := []*groups{build(5, 4, 2, 2, 1, 1, 1, 1), build(4, 3, 2, 1, 1, 1, 1, 1, 1, 1)}
	key := []int{1, 3, 5, 7, 11, 13, 15, 17, 21, 33}
	var ok [10][10]bool
	for g, x := range key {
		for h, y := range key {
			ok[g][h] = gcd(x, y) == 1
		}
	}
	dp := []int32{1}
	rows, cols, width := 1, 1, 1
	for step := 0; step < 17; step++ {
		s := sets[step%2]
		codes := s.layer[step/2+1]
		size := len(s.count)
		next := make([]int32, len(codes)*rows*size)
		for i, code := range codes {
			for g, c := range s.count {
				used := code / s.stride[g] % (c + 1)
				if used == 0 {
					continue
				}
				prev := s.rank[code-s.stride[g]]
				for j := 0; j < rows; j++ {
					var ways int64
					for h := 0; h < width; h++ {
						if ok[g][h] {
							ways += int64(dp[(j*cols+prev)*width+h])
						}
					}
					next[(i*rows+j)*size+g] = int32(ways % mod)
				}
			}
		}
		cols, rows, width, dp = rows, len(codes), size, next
	}
	// Both halves include the same central even group.
	var total int64
	even := sets[0]
	for i, code := range even.layer[9] {
		for g, c := range even.count {
			if code/even.stride[g]%(c+1) == 0 {
				continue
			}
			other := even.rank[len(even.rank)-1-code+even.stride[g]]
			for j := 0; j < cols; j++ {
				x := int64(dp[(i*cols+j)*width+g])
				y := int64(dp[(other*cols+cols-1-j)*width+g])
				total += x * y % mod
			}
		}
	}
	total %= mod
	for _, side := range sets {
		for _, c := range side.count {
			for j := 2; j <= c; j++ {
				total = total * int64(j) % mod
			}
		}
	}
	return int(total)
}

func main() {
	fmt.Println(solve())
}
