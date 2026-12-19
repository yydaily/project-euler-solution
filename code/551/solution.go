package main

import (
	"fmt"
)

type jumpKey struct{ scale, prefix, offset int64 }
type result struct{ end, count int64 }

var memo = make(map[jumpKey]result)

func jump(scale, prefix, offset int64) result {
	if scale == 1 {
		return result{prefix, 1}
	}
	key := jumpKey{scale, prefix, offset}
	if v, ok := memo[key]; ok {
		return v
	}
	unit, count := scale/10, int64(0)
	for offset < scale {
		digit := offset / unit
		part := jump(unit, prefix+digit, offset%unit)
		offset = digit*unit + part.end
		count += part.count
	}
	memo[key] = result{offset, count}
	return memo[key]
}
func solve(n int64) int64 {
	value, left, scale := int64(1), n-1, int64(100000000000000000)
	for left > 0 {
		high := value / scale
		sum := int64(0)
		for x := high; x > 0; x /= 10 {
			sum += x % 10
		}
		part := jump(scale, sum, value%scale)
		if part.count <= left {
			value = high*scale + part.end
			left -= part.count
		} else {
			scale /= 10
		}
	}
	return value
}
func main() { fmt.Println(solve(1000000000000000)) }
