package main

import "fmt"

const users = 1000000

func main() {
	var window [55]int
	index := 0
	nextNumber := func() int {
		i := index % 55
		index++
		k := int64(index)
		if k <= 55 {
			window[i] = int((100003 - 200003*k + 300007*k*k*k) % users)
		} else {
			// Slot i holds S(k-55), and i+31 holds S(k-24).
			window[i] = (window[i] + window[(i+31)%55]) % users
		}
		return window[i]
	}

	// Each root stores the negative size of its component.
	parent := make([]int, users)
	for i := range parent {
		parent[i] = -1
	}
	find := func(x int) int {
		for parent[x] >= 0 {
			if parent[parent[x]] >= 0 {
				parent[x] = parent[parent[x]]
			}
			x = parent[x]
		}
		return x
	}
	pm, calls := 524287, 0
	for -parent[pm] < 990000 {
		a, b := nextNumber(), nextNumber()
		if a == b {
			continue
		}
		calls++
		a, b = find(a), find(b)
		if a == b {
			continue
		}
		if parent[a] > parent[b] {
			a, b = b, a
		}
		parent[a] += parent[b]
		parent[b] = a
		if pm == b {
			pm = a
		}
	}
	fmt.Println(calls)
}
