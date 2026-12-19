package main

import "fmt"

var memo = map[int64]int64{}

func visible(n int64) int64 {
	if t, ok := memo[n]; ok {
		return t
	}
	total := n * (n + 1) / 2
	for left := int64(2); left <= n; {
		q := n / left
		right := n / q
		total -= (right - left + 1) * visible(q)
		left = right + 1
	}
	memo[n] = total
	return total
}
func main() {
	const n int64 = 100000000
	fmt.Println(6 * (n*(n+1)/2 - visible(n)))
}
