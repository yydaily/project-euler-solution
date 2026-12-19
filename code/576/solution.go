package main

import (
	"fmt"
	"math/big"
	"sort"
)

const base int64 = 1000000000000
const scale int64 = 1000000000000000000

type event struct{ position, change int64 }

func point(hi, lo, k int64) int64 {
	q, r := k*lo/base, k*lo%base
	return (k*hi+q)%base*1000000 + r/1000000
}

func solve(n, gap int64) float64 {
	var events []event
	var total int64
	for p := int64(2); p <= n; p++ {
		d := int64(2)
		for d*d <= p && p%d != 0 {
			d++
		}
		if d*d <= p {
			continue
		}
		u := new(big.Int).Exp(big.NewInt(10), big.NewInt(48), nil)
		u.Quo(u, big.NewInt(p)).Sqrt(u)
		hi := new(big.Int).Quo(u, big.NewInt(base)).Int64()
		lo := new(big.Int).Mod(u, big.NewInt(base)).Int64()
		var a, b int64
		for j := int64(1); a == 0 || b == 0; j++ {
			x := point(hi, lo, j)
			if x <= 2 || scale-x <= 2 || (x >= gap-2 && x <= gap+2) || (x >= scale-gap-2 && x <= scale-gap+2) {
				panic("precision")
			}
			if a == 0 && x < gap {
				a = j
			}
			if b == 0 && x > scale-gap {
				b = j
			}
		}
		if a+b >= 1000000 {
			panic("range")
		}
		total += a * hi
		k := a
		var previous int64
		for k != b {
			var position, change int64
			if k > b {
				k -= b
				position = point(hi, lo, k) - gap
				change = -b * hi
			} else {
				position = point(hi, lo, k)
				k += a
				change = a * hi
			}
			if position <= previous+2 || position >= scale-gap-2 {
				panic("order")
			}
			previous = position
			events = append(events, event{position, change})
		}
	}
	sort.Slice(events, func(i, j int) bool { return events[i].position < events[j].position })
	best, last := total, int64(0)
	for _, e := range events {
		if e.position-last <= 2 {
			panic("precision")
		}
		last = e.position
		total += e.change
		best = max(best, total)
	}
	return float64(best) / float64(base)
}
func main() { fmt.Printf("%.4f\n", solve(100, scale/50000)) }
