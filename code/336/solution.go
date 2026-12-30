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
		if car == 0 {
			// The last suffix reversal leaves the first letter untouched.
			var counts [26]int
			for _, tail := range arrangements {
				counts[tail[len(tail)-1]-'A'] += size - 2
			}
			first := 0
			for rank > counts[first] {
				rank -= counts[first]
				first++
			}
			arrangements = slices.DeleteFunc(arrangements, func(s string) bool {
				return s[len(s)-1] != letters[first]
			})
		}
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
