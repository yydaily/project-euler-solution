package main

import (
	"fmt"
	"math"
	"math/bits"
)

func main() {
	const limit = 50_000_000
	root := int(math.Sqrt(limit - 1))
	composite := make([]bool, root+1)
	var squares, cubes, fourths []int
	for p := 2; p <= root; p++ {
		if composite[p] {
			continue
		}
		for i := p * p; i <= root; i += p {
			composite[i] = true
		}
		square := int64(p * p)
		squares = append(squares, int(square))
		if cube := square * int64(p); cube < limit {
			cubes = append(cubes, int(cube))
		}
		if fourth := square * square; fourth < limit {
			fourths = append(fourths, int(fourth))
		}
	}

	seen := make([]uint64, (limit+63)/64)
	for _, fourth := range fourths {
		for _, cube := range cubes {
			base := fourth + cube
			if base+squares[0] >= limit {
				break
			}
			for _, square := range squares {
				value := base + square
				if value >= limit {
					break
				}
				seen[value/64] |= 1 << (value % 64)
			}
		}
	}
	count := 0
	for _, word := range seen {
		count += bits.OnesCount64(word)
	}
	fmt.Println(count)
}
