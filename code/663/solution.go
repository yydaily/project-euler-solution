package main

import (
	"fmt"
)

const block = 64

type node struct{ sum, prefix, suffix, best int64 }

func merge(a, b node) node {
	return node{a.sum + b.sum, max(a.prefix, a.sum+b.prefix), max(b.suffix, b.sum+a.suffix), max(a.best, b.best, a.suffix+b.prefix)}
}
func rebuild(data []int64, start int) node {
	x := data[start]
	t := node{x, x, x, x}
	for _, v := range data[start+1 : min(len(data), start+block)] {
		t.sum += v
		t.prefix = max(t.prefix, t.sum)
		t.suffix = max(v, t.suffix+v)
		t.best = max(t.best, t.suffix)
	}
	return t
}
func solve(n, skip, end int) int64 {
	base := 1
	for base*block < n {
		base *= 2
	}
	data := make([]int64, n)
	tree := make([]node, 2*base)
	for i := base; i < len(tree); i++ {
		tree[i] = node{0, -1 << 60, -1 << 60, -1 << 60}
	}
	x, y, z := 0, 0, 1
	var total int64
	for i := 0; i < end; i++ {
		if i == skip {
			for j := 0; j < n; j += block {
				tree[base+j/block] = rebuild(data, j)
			}
			for j := base - 1; j > 0; j-- {
				tree[j] = merge(tree[2*j], tree[2*j+1])
			}
		}
		data[x] += int64(2*y - n + 1)
		if i >= skip {
			j := base + x/block
			tree[j] = rebuild(data, x/block*block)
			for j /= 2; j > 0; j /= 2 {
				tree[j] = merge(tree[2*j], tree[2*j+1])
			}
			total += tree[1].best
		}
		next := (x + y + z) % n
		x, y, z = z, next, (y+z+next)%n
	}
	return total
}
func main() { fmt.Println(solve(10000003, 10000000, 10200000)) }
