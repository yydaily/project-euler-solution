package main

import (
	"fmt"
)

const mod int64 = 1000000000

type node struct {
	left, right                 *node
	first, last, size, priority int64
	reversed                    bool
}

var seed int64

func abs(a int64) int64 {
	if a < 0 {
		return -a
	}
	return a
}
func create(a, b int64) *node {
	seed = (seed*48271 + 1) % 2147483647
	return &node{first: a, last: b, size: abs(a-b) + 1, priority: seed}
}
func size(x *node) int64 {
	if x == nil {
		return 0
	}
	return x.size
}
func (x *node) pull() { x.size = size(x.left) + size(x.right) + abs(x.last-x.first) + 1 }
func (x *node) flip() {
	if x == nil {
		return
	}
	x.left, x.right = x.right, x.left
	x.first, x.last = x.last, x.first
	x.reversed = !x.reversed
}
func (x *node) push() {
	if x.reversed {
		x.left.flip()
		x.right.flip()
		x.reversed = false
	}
}
func join(x, y *node) *node {
	if x == nil {
		return y
	}
	if y == nil {
		return x
	}
	if x.priority > y.priority {
		x.push()
		x.right = join(x.right, y)
		x.pull()
		return x
	}
	y.push()
	y.left = join(x, y.left)
	y.pull()
	return y
}

// Hold any newly cut suffix aside until the original tree is split.
func cut(x *node, k int64) (head, rest, suffix *node) {
	if x == nil {
		return
	}
	x.push()
	before, after := size(x.left), x.size-size(x.right)
	if k <= before {
		head, x.left, suffix = cut(x.left, k)
		rest = x
	} else if k >= after {
		x.right, rest, suffix = cut(x.right, k-after)
		head = x
	} else {
		sign := int64(1)
		if x.first > x.last {
			sign = -1
		}
		start := x.first + sign*(k-before)
		suffix = create(start, x.last)
		x.last = start - sign
		head, rest = x, x.right
		x.right = nil
	}
	x.pull()
	return
}
func split(x *node, k int64) (*node, *node) {
	head, rest, suffix := cut(x, k)
	return head, join(suffix, rest)
}
func score(x *node, offset int64) int64 {
	if x == nil {
		return 0
	}
	x.push()
	i := offset + size(x.left)
	length := abs(x.first-x.last) + 1
	sign := int64(1)
	if x.first > x.last {
		sign = -1
	}
	r := length % (2 * mod)
	s1 := r * (r - 1) / 2 % mod
	s2 := s1 * (2*r - 1) % mod * 666666667 % mod
	value := (i % mod) * (x.first % mod) % mod * (r % mod) % mod
	value += (x.first+sign*i)%mod*s1 + sign*s2
	return (value + score(x.left, offset) + score(x.right, i+length)) % mod
}
func solve(n int64, k int) int64 {
	root := create(0, n-1)
	a, b := int64(1), int64(1)
	for i := 0; i < k; i++ {
		left, rest := split(root, min(a, b))
		mid, right := split(rest, abs(a-b)+1)
		mid.flip()
		root = join(join(left, mid), right)
		a, b = (a+b)%n, (a+2*b)%n
	}
	return (score(root, 0) + mod) % mod
}
func main() { fmt.Println(solve(1000000000000000000, 1000000)) }
