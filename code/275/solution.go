package main

import (
	"fmt"
	"math/bits"
	"sort"
)

const n = 18
const width = 9
const maskLimit = 1<<width - 1

type move struct {
	profile            int64
	mask, cost, weight int
}

var cache = make(map[int64][]move)

// Pack the components on the frontier as successive nine-bit masks.
func advance(old int64, mask int) int64 {
	for p := old; p != 0; p >>= width {
		if p&int64(mask) == 0 {
			return -1
		}
	}
	var profile int64
	remaining := mask
	for remaining != 0 {
		group := remaining & -remaining
		for {
			before := group
			group |= (group<<1 | group>>1) & mask
			for p := old; p != 0; p >>= width {
				if p&int64(group) != 0 {
					group |= int(p) & mask
				}
			}
			if before == group {
				break
			}
		}
		profile = profile<<width | int64(group)
		remaining ^= group
	}
	return profile
}

func moves(old int64) []move {
	if result, ok := cache[old]; ok {
		return result
	}
	var result []move
	for mask := 1; mask <= maskLimit; mask++ {
		profile := advance(old, mask)
		if profile < 0 {
			continue
		}
		weight := 0
		for x := 0; x < width; x++ {
			if mask&(1<<x) != 0 {
				weight += x
			}
		}
		result = append(result, move{profile, mask, bits.OnesCount(uint(mask)), weight})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].cost < result[j].cost })
	cache[old] = result
	return result
}

// Top to bottom. Key bit zero records whether the left edge was touched.
func rows(symmetric bool) int64 {
	var dp [n]map[int64][]int64
	for i := range dp {
		dp[i] = make(map[int64][]int64)
	}
	dp[0][0] = []int64{1}
	var total int64
	for used := 0; used < n; used++ {
		for key, counts := range dp[used] {
			for _, m := range moves(key >> 1) {
				if used+m.cost > n {
					break
				}
				size, shift := used+m.cost, m.weight
				if symmetric {
					size = used + 2*m.cost - (m.mask & 1)
					shift = 0
				}
				hit := (key | int64(m.mask)) & 1
				if size < n {
					next := m.profile<<1 | hit
					out := dp[size][next]
					if out == nil {
						length := size*(width-1) + 1
						if symmetric {
							length = 1
						}
						out = make([]int64, length)
						dp[size][next] = out
					}
					for s, v := range counts {
						out[s+shift] += v
					}
				} else if size == n && hit != 0 && m.profile <= maskLimit {
					for s, v := range counts {
						moment := s + shift
						if moment%n == 0 && (m.mask>>(moment/n))&1 != 0 {
							total += v
						}
					}
				}
			}
		}
		dp[used] = nil
	}
	return total
}

// Left to right for widths above nine. Mark exactly one support column.
func columns() int64 {
	type state struct {
		profile      int64
		used, moment int
		marked       bool
	}
	dp := map[state]int64{{}: 1}
	var total int64
	for x := 0; x < n; x++ {
		next := make(map[state]int64)
		for a, ways := range dp {
			for _, m := range moves(a.profile) {
				size := a.used + m.cost
				if size+max(0, width-x) > n {
					break
				}
				s := a.moment + x*m.cost
				support := !a.marked && m.mask&1 != 0
				if size == n {
					if m.profile <= maskLimit && ((a.marked && s == 0) || (support && s == n*x)) {
						total += ways
					}
					continue
				}
				lower := s + (n-size)*(x+1)
				if !a.marked || lower <= 0 {
					next[state{m.profile, size, s, a.marked}] += ways
				}
				if support && lower <= n*x {
					next[state{m.profile, size, s - n*x, true}] += ways
				}
			}
		}
		dp = next
	}
	return total
}

func main() { fmt.Println((rows(false) + columns() + rows(true)) / 2) }
