package main

import (
	"container/heap"
	"fmt"
	"sort"
)

const mod int64 = 1234567891

type minHeap []int

func (h minHeap) Len() int            { return len(h) }
func (h minHeap) Less(i, j int) bool  { return h[i] < h[j] }
func (h minHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x interface{}) { *h = append(*h, x.(int)) }
func (h *minHeap) Pop() interface{}   { a := *h; x := a[len(a)-1]; *h = a[:len(a)-1]; return x }

func power(a, e, m int64) int64 {
	r := int64(1)
	for e > 0 {
		if e%2 == 1 {
			r = r * a % m
		}
		a = a * a % m
		e /= 2
	}
	return r
}

func solve(n int, rounds int64) int64 {
	h := make(minHeap, n-1)
	for i := range h {
		h[i] = i + 2
	}
	for rounds > 0 && h[0]*h[0] < n {
		h[0] *= h[0]
		heap.Fix(&h, 0)
		rounds--
	}
	sort.Ints(h)
	e := power(2, rounds/int64(n-1), mod-1)
	extra := int(rounds % int64(n-1))
	var sum int64
	for i, x := range h {
		v := power(int64(x), e, mod)
		if i < extra {
			v = v * v % mod
		}
		sum = (sum + v) % mod
	}
	return sum
}

func main() {
	fmt.Println(solve(10000, 10000000000000000))
}
