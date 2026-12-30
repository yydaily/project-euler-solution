package main

import (
	"fmt"
	"math/bits"
)

type state struct{ seen, twice, hit int }

func count(d int) int64 {
	mask := (1 << d) - 1
	rotate := func(s, r int) int { return ((s << r) | (s >> (d - r))) & mask }
	image, multiple := make([]int, mask+1), make([]int, mask+1)
	for s := 1; s <= mask; s++ {
		t := s & (s - 1)
		bit := 1 << (10 * bits.TrailingZeros(uint(s)) % d)
		image[s] = image[t] | bit
		multiple[s] = multiple[t] | (image[t] & bit)
	}
	if d%2 != 0 && d%5 != 0 {
		// For k distinct residues, process prefixes of lengths k-1 then k.
		layers := make([][]int, d+1)
		for s := 1; s <= mask; s += 2 {
			k := bits.OnesCount(uint(s))
			layers[k] = append(layers[k], s)
		}
		dp := [2][]int64{make([]int64, 1<<(d-1)), make([]int64, 1<<(d-1))}
		dp[0][0] = 1
		for k := 1; k <= d; k++ {
			for hit := 0; hit <= 1; hit++ {
				first := 0
				if k == 1 || hit == 1 {
					first = 1
				}
				for _, s := range layers[k] {
					ways := dp[hit][s>>1]
					if ways == 0 {
						continue
					}
					for digit := first; digit < 10; digit++ {
						a := rotate(s, digit%d)
						used := hit + (a & 1)
						if used <= 1 {
							dp[used][image[a]>>1] += ways
						}
					}
				}
			}
		}
		return dp[1][mask>>1]
	}

	dp := map[state]int64{{1, 0, 0}: 1}
	for pos := 0; pos < d; pos++ {
		next := make(map[state]int64)
		for key, ways := range dp {
			for digit := 0; digit < 10; digit++ {
				if pos == 0 && digit == 0 {
					continue
				}
				r := digit % d
				a, b := rotate(key.seen, r), rotate(key.twice, r)
				used := key.hit + (a & 1)
				if b&1 != 0 || used > 1 {
					continue
				}
				scaled := image[a]
				repeated := 0
				if used == 0 {
					repeated = multiple[a] | image[b] | (scaled & 1)
				}
				next[state{scaled | 1, repeated, used}] += ways
			}
		}
		dp = next
	}
	var total int64
	for key, ways := range dp {
		if key.hit == 1 {
			total += ways
		}
	}
	return total
}

func main() {
	var sum int64
	for d := 1; d <= 19; d++ {
		sum += count(d)
	}
	fmt.Println(sum)
}
