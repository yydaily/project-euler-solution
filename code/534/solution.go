package main

import (
	"fmt"
	"math/bits"
)

func visit(n, reach, row, cols, left, right int, history uint64, memo map[uint64]int64) int64 {
	cache := reach <= 6 && row >= reach
	key := history<<4 | uint64(row)
	if cache {
		if v, ok := memo[key]; ok {
			return v
		}
	}
	free := ((1 << n) - 1) &^ (cols | left | right)
	if row == n-1 {
		return int64(bits.OnesCount(uint(free)))
	}
	// The oldest queen still attacks the current row, but not the next one.
	if row >= reach {
		expired := 1 << ((history >> (4*reach - 4)) & 15)
		cols ^= expired
		left ^= expired << reach
		right ^= expired >> reach
	}
	shifted := (history << 4) & ((1 << (4 * reach)) - 1)
	var total int64
	for free != 0 {
		bit := free & -free
		free -= bit
		col := bits.TrailingZeros(uint(bit))
		total += visit(n, reach, row+1, cols|bit, (left|bit)<<1, (right|bit)>>1, shifted|uint64(col), memo)
	}
	if cache {
		memo[key] = total
	}
	return total
}

func split(n, reach, row, cols, left, right int, history uint64, upLeft, upRight int, reverse uint64, memo map[uint64]int64) int64 {
	if row == reach {
		// Rows on opposite sides of this strip cannot attack each other.
		top := (n - reach) / 2
		bottom := n - reach - top
		ways := visit(n, reach, n-top, cols, upLeft, upRight, reverse, memo)
		if ways == 0 {
			return 0
		}
		return ways * visit(n, reach, n-bottom, cols, left, right, history, memo)
	}

	free := ((1 << n) - 1) &^ (cols | left | right)
	var total int64
	for free != 0 {
		bit := free & -free
		free -= bit
		col := uint64(bits.TrailingZeros(uint(bit)))
		total += split(n, reach, row+1, cols|bit, (left|bit)<<1, (right|bit)>>1,
			history<<4|col, upLeft|bit<<(row+1), upRight|bit>>(row+1),
			reverse|col<<(4*row), memo)
	}
	return total
}

func solve(n int) int64 {
	total := int64(1)
	for i := 0; i < n; i++ {
		total *= int64(n)
	}
	for reach := 1; reach < n; reach++ {
		memo := make(map[uint64]int64)
		for col := 0; col < (n+1)/2; col++ {
			bit := 1 << col
			copies := int64(2)
			if 2*col == n-1 {
				copies = 1
			}
			if n-reach >= 2 {
				total += copies * split(n, reach, 1, bit, bit<<1, bit>>1, uint64(col), bit<<1, bit>>1, uint64(col), memo)
			} else {
				total += copies * visit(n, reach, 1, bit, bit<<1, bit>>1, uint64(col), memo)
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(14)) }
