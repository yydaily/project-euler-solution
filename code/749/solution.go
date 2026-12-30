package main

import (
	"fmt"
)

func search(d, slots int, power *[10]int64, total, digits, code, limit int64) int64 {
	return searchBounded(d, slots, power, total, digits, code, limit, 0)
}
func searchBounded(d, slots int, power *[10]int64, total, digits, code, limit, units int64) int64 {
	// The selected digits are all at least d+1.
	if total+int64(slots)*power[d]+1 < int64(d+1)*units {
		return 0
	}
	var answer int64
	if d == 1 {
		delta := (total - digits) % 9
		if delta != 1 && delta != 8 {
			return 0
		}
		candidate := total - 1
		if delta == 8 {
			candidate = total + 1
		}
		for ones := 0; ones <= slots; ones++ {
			n := candidate + int64(ones)
			if n >= limit {
				break
			}
			var mask int64
			for v := n; v > 0; v /= 10 {
				digit := v % 10
				if digit > 0 {
					mask += 1 << (5 * digit)
				}
			}
			if mask == code+32*int64(ones) {
				answer += n
			}
		}
		return answer
	}
	for used := 0; used <= slots && total <= limit; used++ {
		answer += searchBounded(d-1, slots-used, power, total, digits, code, limit, units)
		units = 10*units + 1
		total += power[d]
		digits += int64(d)
		code += 1 << (5 * d)
	}
	return answer
}
func solve(width int) int64 {
	limit, answer := int64(1), int64(0)
	for i := 0; i < width; i++ {
		limit *= 10
	}
	var power [10]int64
	for d := range power {
		power[d] = 1
	}
	for {
		for d := int64(2); d <= 9; d++ {
			power[d] = min(limit+1, power[d]*d*d)
		}
		if power[2] > limit {
			return answer
		}
		answer += search(9, width, &power, 0, 0, 0, limit)
	}
}
func main() { fmt.Println(solve(16)) }
