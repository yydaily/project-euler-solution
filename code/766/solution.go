package main

import (
	"fmt"
	"math/bits"
)

func solve() int {
	// Each 2x2 shape uses row-major bits. Equal pieces form pairs.
	shape := [...]int{7, 7, 14, 14, 5, 5, 15, 3, 1}
	pos := [...]int64{1, 4, 2, 22, 11, 16, 14, 26}
	var masks [9][30]int
	start := int64(6 << 5)
	for i, s := range shape {
		if i < 8 {
			start |= pos[i] << (10 + 5*i)
		}
		for p := 0; p < 30; p++ {
			if s&10 != 0 && p%6 == 5 || s&12 != 0 && p >= 24 {
				continue
			}
			for j := 0; j < 4; j++ {
				if s>>j&1 != 0 {
					masks[i][p] |= 1 << (p + j%2 + j/2*6)
				}
			}
		}
	}
	seen := map[int64]bool{start: true}
	stack := []int64{start}
	for len(stack) > 0 {
		key := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		anchors := key >> 10
		free := 1<<(key&31) | 1<<((key>>5)&31)
		occupied := free
		for i := 0; i < 8; i++ {
			occupied |= masks[i][anchors>>(5*i)&31]
		}
		for i := 0; i < 10; i++ {
			row, shift := i, 10+5*i
			if i >= 8 {
				row, shift = 8, 5*(i-8)
			}
			p := int(key >> shift & 31)
			old := masks[row][p]
			for _, d := range []int{-6, 6, -1, 1} {
				q := p + d
				if q < 0 || q >= 30 || (d == 1 || d == -1) && p/6 != q/6 {
					continue
				}
				next := masks[row][q]
				if next == 0 {
					continue
				}
				moved := anchors
				if i >= 8 {
					if next&occupied != 0 {
						continue
					}
				} else {
					if next&^(old|free) != 0 {
						continue
					}
					moved += int64(d) << (5 * i)
					other := i ^ 1
					r := int(anchors >> (5 * other) & 31)
					if shape[i] == shape[other] && (q < r) != (i < other) {
						moved += int64(r-q) * ((1 << (5 * i)) - (1 << (5 * other)))
					}
				}
				empty := uint(free ^ old ^ next)
				lo, hi := bits.TrailingZeros(empty), bits.TrailingZeros(empty&(empty-1))
				state := moved<<10 | int64(lo|hi<<5)
				if !seen[state] {
					seen[state] = true
					stack = append(stack, state)
				}
			}
		}
	}
	return len(seen)
}
func main() { fmt.Println(solve()) }
