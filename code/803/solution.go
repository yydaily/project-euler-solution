package main

import (
	"fmt"
)

const A uint64 = 25214903917
const mask uint64 = (1 << 48) - 1

func matches(x uint64, digits []uint64, radix uint64) bool {
	for _, v := range digits[1:] {
		x = (A*x + 11) & mask
		if (x>>16)%radix != v%radix {
			return false
		}
	}
	return true
}

func state(word string) uint64 {
	digits := make([]uint64, len(word))
	for i, c := range word {
		if c >= 'a' {
			digits[i] = uint64(c - 'a')
		} else {
			digits[i] = uint64(c - 'A' + 26)
		}
	}
	var result uint64
	found := 0
	for low := uint64(0); low < 65536; low++ {
		first := digits[0]<<16 + low
		if !matches(first, digits, 4) {
			continue
		}
		for s := first; s <= mask; s += 52 * 65536 {
			if matches(s, digits, 52) {
				result = s
				found++
			}
		}
	}
	if found != 1 {
		panic("Expected one match")
	}
	return result
}

func solve() uint64 {
	x, target := state("PuzzleOne"), state("LuckyText")
	steps, a, b := uint64(0), A, uint64(11)
	for bit := uint64(1); bit <= mask; bit <<= 1 {
		if (x^target)&bit != 0 {
			x = (a*x + b) & mask
			steps += bit
		}
		b = (a + 1) * b & mask
		a = a * a & mask
	}
	return steps
}

func main() {
	fmt.Println(solve())
}
