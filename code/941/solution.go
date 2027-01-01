package main

import (
	"fmt"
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

func solve(n int) int64 {
	high := make([]int16, n)
	data := make([]int64, n)
	var ends, pos [4096]int
	var x int64
	for i := range data {
		x = (920461*x + 800217387569) % limit
		order := key(x)
		high[i] = int16(order >> 32)
		data[i] = (order&0xffffffff)<<31 | (x % mod)
		ends[high[i]]++
	}

	// Partition by the top 12 bits in place.
	start, largest := 0, 0
	for b, size := range ends {
		if size > largest {
			largest = size
		}
		pos[b] = start
		start += size
		ends[b] = start
	}
	for b, end := range ends {
		for pos[b] < end {
			i := pos[b]
			j := pos[high[i]]
			pos[high[i]]++
			high[i], high[j] = high[j], high[i]
			data[i], data[j] = data[j], data[i]
		}
	}

	// Reuse a buffer as large as the largest bucket for four stable byte passes.
	tmp := make([]int64, largest)
	start = 0
	for _, end := range ends {
		if end == start {
			continue
		}
		src, dst := data[start:end], tmp[:end-start]
		for shift := 31; shift < 63; shift += 8 {
			var freq [256]int
			for _, v := range src {
				freq[v>>shift&255]++
			}
			offset := 0
			for j, size := range freq {
				freq[j] = offset
				offset += size
			}
			for _, v := range src {
				j := v >> shift & 255
				dst[freq[j]] = v
				freq[j]++
			}
			src, dst = dst, src
		}
		start = end
	}
	var total int64
	for i, v := range data {
		total = (total + int64(i+1)*(v&0x7fffffff)) % mod
	}
	return total
}

func main() {
	fmt.Println(solve(10000000))
}
