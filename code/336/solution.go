package main

import (
	"fmt"
	"slices"
	"sort"
)

func maximix(size, rank int) string {
	letters := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	arrangements := []string{string([]byte{letters[size-1], letters[size-2]})}
	for car := size - 3; car >= 0; car-- {
		next := make([]string, 0, len(arrangements)*(size-car-2))
		for _, tail := range arrangements {
			// Undo the full reversal, then a proper suffix reversal.
			rev := []byte(tail)
			slices.Reverse(rev)
			rev = append(rev, letters[car])
			for i := 1; i+1 < len(rev); i++ {
				slices.Reverse(rev[i:])
				next = append(next, string(rev))
				slices.Reverse(rev[i:])
			}
		}
		arrangements = next
	}
	sort.Strings(arrangements)
	return arrangements[rank-1]
}

func main() { fmt.Println(maximix(11, 2011)) }
