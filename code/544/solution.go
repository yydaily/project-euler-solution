package main

import (
	"fmt"
	"slices"
)

const mod int64 = 1000000007
const width, height = 9, 10
const degree = width*height + 1

type partition [width]int

func inverse(a int64) int64 {
	b := int64(1)
	for e := mod - 2; e > 0; e >>= 1 {
		if e&1 != 0 {
			b = b * a % mod
		}
		a = a * a % mod
	}
	return b
}
func solve(n int64) int64 {
	var states []partition
	ids := make(map[partition]int)
	number := func(s partition) int {
		var names [width + 1]int
		next := 1
		for j, x := range s {
			if names[x] == 0 {
				names[x] = next
				next++
			}
			s[j] = names[x]
		}
		if _, ok := ids[s]; !ok {
			ids[s] = len(states)
			states = append(states, s)
		}
		return ids[s]
	}
	var start partition
	for i := range start {
		start[i] = i + 1
	}
	number(start)
	var moves [][2 * width]int
	for i := 0; i < len(states); i++ {
		s := states[i]
		var row [2 * width]int
		for j := range s {
			t := s
			t[j] = 0
			row[2*j] = number(t)
			if j == 0 {
				continue
			}
			t = s
			for k, x := range s {
				if x == s[j] {
					t[k] = s[j-1]
				}
			}
			row[2*j+1] = number(t)
		}
		moves = append(moves, row)
	}
	dp := make([][degree + 1]int64, len(states))
	for q := 1; q <= degree; q++ {
		dp[0][q] = 1
	}
	for r := 0; r < height; r++ {
		for op := 0; op < 2*width; op++ {
			vertical := op%2 == 0
			if vertical && r == 0 || op == 1 {
				continue
			}
			// Every destination is a fixed point. Apply its own contribution first.
			for i := range states {
				if moves[i][op] != i {
					continue
				}
				if !vertical {
					clear(dp[i][:])
					continue
				}
				for q := 1; q <= degree; q++ {
					dp[i][q] = int64(q-1) * (dp[i][q] % mod)
				}
			}
			for i := range states {
				dest := moves[i][op]
				if dest == i {
					continue
				}
				for q := 1; q <= degree; q++ {
					v := dp[i][q] % mod
					if vertical {
						v = -v
					}
					dp[i][q] = v
					dp[dest][q] -= v
				}
			}
		}
	}
	// Close all remaining components and interpolate the prefix sum.
	var values [degree + 1]int64
	for i, s := range states {
		blocks := slices.Max(s[:])
		for q := 1; q <= degree; q++ {
			v := dp[i][q]
			for j := 0; j < blocks; j++ {
				v = v * int64(q) % mod
			}
			values[q] = (values[q] + v + mod) % mod
		}
	}
	var prefix, total int64
	for i := int64(1); i <= degree; i++ {
		prefix = (prefix + values[i]) % mod
		num, den := int64(1), int64(1)
		for j := int64(0); j <= degree; j++ {
			if i == j {
				continue
			}
			num = num * ((n - j) % mod) % mod
			den = den * (i - j + mod) % mod
		}
		total = (total + prefix*num%mod*inverse(den)) % mod
	}
	return total
}
func main() { fmt.Println(solve(1112131415)) }
