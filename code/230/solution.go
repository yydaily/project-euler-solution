package main

import (
	"fmt"
	"sort"
)

const a = "1415926535897932384626433832795028841971693993751058209749445923078164062862089986280348253421170679"
const b = "8214808651328230664709384460955058223172535940812848111745028410270193852110555964462294895493038196"

func digit(position int64, lengths []int64) byte {
	term := sort.Search(len(lengths), func(i int) bool { return lengths[i] >= position })
	for term >= 2 {
		// Positions are one-based, including the last digit of the left word.
		left := lengths[term-2]
		if position <= left {
			term -= 2
		} else {
			position -= left
			term--
		}
	}
	if term == 0 {
		return a[position-1]
	}
	return b[position-1]
}

func main() {
	var positions [18]int64
	power := int64(1)
	for n := range positions {
		positions[n] = int64(127+19*n) * power
		power *= 7
	}
	lengths := []int64{int64(len(a)), int64(len(b))}
	for lengths[len(lengths)-1] < positions[len(positions)-1] {
		n := len(lengths)
		lengths = append(lengths, lengths[n-2]+lengths[n-1])
	}
	for n := len(positions) - 1; n >= 0; n-- {
		fmt.Printf("%c", digit(positions[n], lengths))
	}
	fmt.Println()
}
