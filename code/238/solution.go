package main

import (
	"fmt"
	"math/bits"
	"strconv"
)

func period() []byte {
	const seed = 14025256
	value := int64(seed)
	var digits []byte
	for {
		digits = strconv.AppendInt(digits, value, 10)
		value = value * value % 20300713
		if value == seed {
			return digits
		}
	}
}

func solve(limit int64) int64 {
	digits := period()
	size := 0
	for _, c := range digits {
		size += int(c - '0')
	}

	// Bit k-1 marks a positive prefix sum k. Pad with one zero word.
	ends := make([]uint64, (size+63)/64+1)
	end := -1
	for _, c := range digits {
		end += int(c - '0')
		ends[end/64] |= 1 << (end % 64)
	}

	full, tail := limit/int64(size), int(limit%int64(size))
	var total int64
	for first := 0; first < size; {
		// Keep all targets in this block at the same multiplicity.
		stop, copies := size, full
		if first < tail {
			stop, copies = tail, full+1
		}
		width := stop - first
		if width > 64 {
			width = 64
		}
		remaining := ^uint64(0) >> (64 - width)
		target := first
		for i, c := range digits {
			// Read 64 consecutive bits, wrapping at the digit sum of the period.
			j, shift := target/64, target%64
			window := ends[j]>>shift | ends[j+1]<<(64-shift)
			if size-target < width {
				window |= ends[0] << (size - target)
			}
			reached := remaining & window
			remaining ^= reached
			total += copies * int64(i+1) * int64(bits.OnesCount64(reached))
			if remaining == 0 {
				break
			}
			target += int(c - '0')
			if target >= size {
				target -= size
			}
		}
		first += width
	}
	return total
}

func main() { fmt.Println(solve(2_000_000_000_000_000)) }
