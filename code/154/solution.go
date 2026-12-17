package main

import "fmt"

const n, block = 200000, 625 // Four base-5 digits.

func digitSums(base int) []int {
	sums := make([]int, n+1)
	for i := 1; i <= n; i++ {
		sums[i] = sums[i/base] + i%base
	}
	return sums
}

func main() {
	binary, five := digitSums(2), digitSums(5)
	need2, need5 := binary[n]+12, five[n]+48
	total := 0
	for carry := 0; carry <= 2; carry++ {
		low, high := n%block+carry*block, n/block-carry
		groups := make(map[int][][3]int)
		for a := 0; a < block; a++ {
			for b := 0; b < block; b++ {
				c := low - a - b
				if c < 0 || c >= block {
					continue
				}
				weight := five[a] + five[b] + five[c]
				groups[weight] = append(groups[weight], [3]int{a, b, c})
			}
		}

		// Only the high parts are sorted. Low triples are ordered.
		for x := 0; 3*x <= high; x++ {
			for y := x; 2*y <= high-x; y++ {
				z := high - x - y
				threshold := need5 - five[x] - five[y] - five[z]
				count := 0
				for weight, triples := range groups {
					if weight < threshold {
						continue
					}
					for _, t := range triples {
						if binary[x*block+t[0]]+binary[y*block+t[1]]+binary[z*block+t[2]] >= need2 {
							count++
						}
					}
				}
				ways := 6
				if x == z {
					ways = 1
				} else if x == y || y == z {
					ways = 3
				}
				total += count * ways
			}
		}
	}
	fmt.Println(total)
}
