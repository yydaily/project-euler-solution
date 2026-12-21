package main

import (
	"fmt"
	"sort"
)

const limit int64 = 1000000000000
const mod int64 = 1234567891

func power(e int) int64 {
	x := int64(1)
	for ; e > 0; e-- {
		x *= 10
	}
	return x
}

func floorBlock(x int64) (int64, int) {
	var digits [12]int64
	for {
		y := x
		for j := 11; j >= 0; j-- {
			digits[j] = y % 10
			y /= 10
		}
		p, j := 1, 1
		for ; j < 12; j++ {
			if digits[j] < digits[j-p] {
				break
			}
			if digits[j] > digits[j-p] {
				p = j + 1
			}
		}
		if j == 12 && 12%p == 0 {
			return x, p
		}
		step := power(12 - j)
		x = x/step*step - 1
	}
}

func key(x int64) int64 {
	y, best, place := x, x, limit/10
	shift, period := 0, 12
	for i := 1; i < 12; i++ {
		y = y%place*10 + y/place
		if y == x {
			period = i
			break
		}
		if y < best {
			best = y
			shift = i
		}
	}
	if x == limit-1 {
		return limit * 12
	}
	if shift == 0 {
		return best * 12
	}
	scale := power(shift)
	if best%scale != scale-1 {
		return best*12 + int64(period-shift)
	}
	if best == scale-1 {
		return limit*12 + int64(12-shift)
	}
	offset := -shift
	if period == 12 {
		best -= scale - 1
	}
	for offset < 0 {
		var length int
		best, length = floorBlock(best - 1)
		offset += length
	}
	return best*12 + int64(offset)
}

type item struct{ order, value int64 }

func solve(n int) int64 {
	items := make([]item, n)
	var x, total int64
	for i := range items {
		x = (920461*x + 800217387569) % limit
		items[i] = item{key(x), x % mod}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].order < items[j].order })
	for i, v := range items {
		total = (total + int64(i+1)*v.value) % mod
	}
	return total
}

func main() {
	fmt.Println(solve(10000000))
}
