package main

import (
	"fmt"
)

func solve(target int) int64 {
	var a, b, c, d, sum int64 = 2, 3, 3, 2, 0
	count := 0
	for p := 2; ; p++ {
		prime := true
		for q := 2; q*q <= p; q++ {
			if p%q == 0 {
				prime = false
				break
			}
		}
		if !prime {
			continue
		}
		a, b, c, d = 2*a+b, a, 2*c+d, c
		var prev [4]int64
		var prior int64
		mark, saved, span, left := 0, 0, 1, p
		for {
			for c*(c+d) > 0 && a/c == (a+b)/(c+d) {
				v := a / c
				sum += v
				count++
				if count == target {
					return sum
				}
				a, b, c, d = c, d, a-v*c, b-v*d
			}
			if left == 0 {
				break
			}
			state := [4]int64{a, b, c, d}
			if state == prev {
				steps, out := mark-left, count-saved
				copies := left / steps
				if r := (target - count - 1) / out; r < copies {
					copies = r
				}
				left -= steps * copies
				sum += (sum - prior) * int64(copies)
				count += out * copies
				if left == 0 {
					break
				}
			}
			if mark == 0 || mark-left >= span {
				prev, mark, saved, prior = state, left, count, sum
				span *= 2
			}
			a, b, c, d = a+b, a, c+d, c
			left--
		}
	}
}

func main() {
	fmt.Println(solve(100000000))
}
