package main

import "fmt"

func main() {
	const limit = 1_000_000
	n, r, count := 100, 0, 0
	value := int64(1) // C(n, r)

	// Search the increasing half of each row, starting at the bottom.
	for 2*r <= n {
		if value <= limit {
			value = value * int64(n-r) / int64(r+1) // C(n, r + 1)
			r++
		} else {
			// By symmetry, every column from r through n - r qualifies.
			count += n - 2*r + 1
			// Earlier columns cannot grow when n decreases, so keep r.
			value = value * int64(n-r) / int64(n) // C(n - 1, r)
			n--
		}
	}
	fmt.Println(count)
}
