package main

import (
	"fmt"
	"strconv"
	"strings"
)

func ten(exponent int) int64 {
	result := int64(1)
	for i := 0; i < exponent; i++ {
		result *= 10
	}
	return result
}

func number(text string) int64 {
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		panic(err)
	}
	return value
}

func window(x int64, length int) string {
	text := strconv.FormatInt(x, 10)
	end := len(text) + length - 1
	for len(text) < end {
		x++
		text += strconv.FormatInt(x, 10)
	}
	return text[:end]
}

func before(bound, period, offset, scale int64) int64 {
	return bound/period*scale + min(scale, max(0, bound%period-offset))
}

// Count starts in width-digit numbers strictly below stop.
func occurrences(target string, width int, stop int64) int64 {
	first := ten(width - 1)
	var total int64
	length := len(target)
	if stop == 10*first {
		// Only the last number has a longer successor.
		stop--
		text := window(stop, length)
		for i := 0; i < width; i++ {
			if strings.HasPrefix(text[i:], target) {
				total++
			}
		}
	}
	for tail := 0; tail+length <= width; tail++ {
		scale := ten(tail)
		period, offset := scale*ten(length), number(target)*scale
		total += before(stop, period, offset, scale) - before(first, period, offset, scale)
	}
	// A suffix of x matches the first j digits. The rest starts at x + 1.
	for j := 1; j < length && j <= width; j++ {
		if target[j] == '0' {
			continue
		}
		suffix, step, rest := number(target[:j]), ten(j), target[j:]
		if len(rest) >= width {
			x := number(rest[:width]) - 1
			if first <= x && x < stop && x%step == suffix && strings.HasPrefix(window(x, length)[width-j:], target) {
				total++
			}
		} else {
			scale := ten(width - len(rest))
			start := number(rest)*scale - 1
			low, high := max(first, start), min(stop, start+scale)
			x := low + (suffix+step-low%step)%step
			if x < high {
				total += 1 + (high-1-x)/step
			}
		}
	}
	return total
}

func position(n int64) int64 {
	target := strconv.FormatInt(n, 10)
	rank, first, skipped := n, int64(1), int64(0)
	width := 1
	for {
		count := occurrences(target, width, first*10)
		if rank <= count {
			break
		}
		rank -= count
		skipped += 9 * first * int64(width)
		first *= 10
		width++
	}
	low, high := first, first*10
	for low+1 < high {
		mid := (low + high) / 2
		if occurrences(target, width, mid) < rank {
			low = mid
		} else {
			high = mid
		}
	}
	rank -= occurrences(target, width, low)
	text := window(low, len(target))
	for i := 0; i < width; i++ {
		if strings.HasPrefix(text[i:], target) {
			rank--
			if rank == 0 {
				return skipped + (low-first)*int64(width) + int64(i+1)
			}
		}
	}
	panic("No matching position")
}

func main() {
	var total int64
	n := int64(1)
	for k := 1; k <= 13; k++ {
		n *= 3
		total += position(n)
	}
	fmt.Println(total)
}
