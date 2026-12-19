package main

import (
	"fmt"
	"strconv"
)

const mod = 1000000007

type block struct{ length, power, value, geom, pre, suf, total int64 }

func concat(a, b block) block {
	return block{(a.length + b.length) % mod, a.power * b.power % mod, (a.value*b.power + b.value) % mod,
		(a.geom + a.power*b.geom) % mod, (a.pre + b.pre + a.value*b.geom) % mod,
		(a.suf*b.power + a.length*b.value + b.suf) % mod,
		(a.total + b.total + a.suf*b.geom + a.length*b.pre) % mod}
}

func primeBlock(n int) block {
	limit := 16*n + 100
	composite := make([]bool, limit)
	for p := 2; p*p < limit; p++ {
		if !composite[p] {
			for j := p * p; j < limit; j += p {
				composite[j] = true
			}
		}
	}
	r := block{power: 1}
	for p := 2; p < limit; p++ {
		if composite[p] {
			continue
		}
		for _, c := range strconv.Itoa(p) {
			d := int64(c - '0')
			r.length++
			r.power = r.power * 10 % mod
			r.value = (10*r.value + d) % mod
			r.geom = (r.geom + r.power) % mod
			r.pre = (r.pre + r.value) % mod
			r.suf = (10*r.suf + r.length*d) % mod
			r.total = (r.total + r.suf) % mod
		}
		n--
		if n == 0 {
			return r
		}
	}
	panic("prime bound")
}

func solve(n int, k int64) int64 {
	b, result := primeBlock(n), block{power: 1}
	for k > 0 {
		if k&1 != 0 {
			result = concat(result, b)
		}
		b = concat(b, b)
		k >>= 1
	}
	return result.total
}
func main() { fmt.Println(solve(1000000, 1000000000000)) }
