package main

import (
	"fmt"
	"slices"
	"sort"
)

func longest(n int) int {
	if n == 1 {
		return 1
	}
	m := n
	for m%3 == 0 {
		m /= 3
	}
	if m == 1 {
		// For powers of three the whole horizontal cycle is optimal.
		length := 1
		for x := 2; x != 1; x = 2 * x % n {
			length++
		}
		return length
	}
	prefix := 0
	for p := 2; p <= 3; p++ {
		e := 0
		for m := n; m%p == 0; m /= p {
			e++
		}
		prefix = max(prefix, e)
	}
	keys := make([]int64, 0, n+prefix)
	x, y := 1%n, 1%n
	for len(keys) < cap(keys) {
		key := int64(x)*int64(n) + int64(y)
		if len(keys) > prefix && key == keys[prefix] {
			break
		}
		keys = append(keys, key)
		x, y = 2*x%n, 3*y%n
	}
	slices.Sort(keys)
	length := 0
	for _, key := range keys {
		value := key % int64(n)
		pos := sort.Search(length, func(i int) bool { return keys[i] > value })
		keys[pos] = value
		if pos == length {
			length++
		}
	}
	return length
}

func main() {
	sum := 0
	for k := 1; k <= 30; k++ {
		sum += longest(k * k * k * k * k)
	}
	fmt.Println(sum)
}
