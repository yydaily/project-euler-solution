package main

import (
	"fmt"
	"math/bits"
	"sort"
	"strings"
)

const mod int64 = 1_000_000_000
const t = "0110100110010110"

var order [12]int
var totals = map[int64]int64{0: 0, 1: 1, 2: 3, 3: 6, 4: 11}
var counts = make(map[[2]int64]int64)

func init() {
	// Positions 0..5 cover all six triples. Their two alignments give all 5-bit words.
	for i := range order {
		order[i] = i
	}
	sort.Slice(order[:], func(i, j int) bool {
		a, b := order[i], order[j]
		return t[a:a+5] < t[b:b+5]
	})
}

// Number of positive terms with at most n bits.
func total(n int64) int64 {
	if v, ok := totals[n]; ok {
		return v
	}
	m, w := n/2, 1+2*(n%2)
	totals[n] = (4-w)*total(m) + w*total(m+1) - 4
	return totals[n]
}

func groups(n int64, prefix string) []int {
	length := 5
	if n < 5 {
		length = int(n)
	}
	var starts []int
	previous := ""
	for _, i := range order {
		word := t[i : i+length]
		if word == previous || !strings.HasPrefix(word, prefix) {
			continue
		}
		starts = append(starts, i)
		previous = word
	}
	return starts
}

// A group is determined by the prefix of its parent and the start parity.
func groupSize(n int64, i int) int64 {
	if n <= 4 {
		return 1
	}
	m := (n + int64(i%2) + 1) / 2
	key := [2]int64{m, int64(i / 2)}
	if size, ok := counts[key]; ok {
		return size
	}
	var size int64
	for _, j := range groups(m, t[i/2:i/2+3]) {
		size += groupSize(m, j)
	}
	counts[key] = size
	return size
}

// Find an occurrence of the word at the given one-based lexicographic rank.
func locate(n int64, prefix string, rank int64) int64 {
	for _, i := range groups(n, prefix) {
		size := groupSize(n, i)
		if rank <= size {
			if n <= 4 {
				return int64(i)
			}
			parity := int64(i % 2)
			parent := locate((n+parity+1)/2, t[i/2:i/2+3], rank)
			return 2*parent + parity
		}
		rank -= size
	}
	panic("invalid rank")
}

// Evaluate the first n blocks, combining pairs via 0 -> 01 and 1 -> 10.
func first(n, zero, one, shift int64) int64 {
	if n == 0 {
		return 0
	}
	m := n / 2
	value := first(m, (zero*shift+one)%mod, (one*shift+zero)%mod, shift*shift%mod)
	if n%2 == 1 {
		block := zero
		if bits.OnesCount64(uint64(m))%2 == 1 {
			block = one
		}
		value = (value*shift + block) % mod
	}
	return value
}

func term(rank int64) int64 {
	if rank == 0 {
		return 0
	}
	lo, hi := int64(1), int64(1)
	for total(hi) < rank {
		hi *= 2
	}
	for lo < hi {
		mid := (lo + hi) / 2
		if total(mid) < rank {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	start := locate(lo, "1", rank-total(lo-1))
	shift, power := int64(1), int64(2)
	for n := lo; n > 0; n /= 2 {
		if n%2 == 1 {
			shift = shift * power % mod
		}
		power = power * power % mod
	}
	return (first(start+lo, 0, 1, 2) + mod - first(start, 0, 1, 2)*shift%mod) % mod
}

func main() {
	var sum, rank int64 = 0, 1
	for k := 1; k <= 18; k++ {
		rank *= 10
		sum += term(rank)
	}
	fmt.Printf("%09d\n", sum%mod)
}
