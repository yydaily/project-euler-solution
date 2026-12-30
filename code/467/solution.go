package main

import (
	"fmt"
	"math/bits"
)

func solve(n int) int64 {
	a, b := make([]int, n), make([]int, n)
	for limit := 16; ; limit *= 2 {
		composite := make([]bool, limit+1)
		p, c := 0, 0
		for i := 2; i <= limit; i++ {
			digit := (i-1)%9 + 1
			if !composite[i] {
				if p < n {
					a[p] = digit
					p++
				}
				for k := i + i; k <= limit; k += i {
					composite[k] = true
				}
			} else if c < n {
				b[c] = digit
				c++
			}
		}
		if p == n && c == n {
			break
		}
	}

	// Bit k represents column n-1-k. Store the horizontal differences of LCS.
	words := (n + 63) / 64
	var same, greater [10][]uint64
	for d := 1; d <= 9; d++ {
		same[d], greater[d] = make([]uint64, words), make([]uint64, words)
	}
	for k := 0; k < n; k++ {
		digit := b[n-1-k]
		bit := uint64(1) << (k % 64)
		same[digit][k/64] |= bit
		for d := 1; d < digit; d++ {
			greater[d][k/64] |= bit
		}
	}
	row, takeA := make([]uint64, words), make([]uint64, n*words)
	for i := n - 1; i >= 0; i-- {
		var borrow uint64
		for w, prev := range row {
			match := same[a[i]][w]
			diff, next := bits.Sub64(prev, match&^prev, borrow)
			borrow = next
			row[w] = (prev | match) & diff
			takeA[i*words+w] = row[w] | (greater[a[i]][w] &^ diff)
		}
	}

	var value int64
	i, j := 0, 0
	for i < n || j < n {
		k := n - 1 - j
		var digit int
		if i < n && j < n && a[i] == b[j] {
			digit = a[i]
			i++
			j++
		} else if j == n || (i < n && takeA[i*words+k/64]>>(k%64)&1 != 0) {
			digit = a[i]
			i++
		} else {
			digit = b[j]
			j++
		}
		value = (10*value + int64(digit)) % 1000000007
	}
	return value
}

func main() { fmt.Println(solve(10000)) }
