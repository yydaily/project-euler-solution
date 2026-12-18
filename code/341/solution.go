package main

import "fmt"

func solve(limit int64) int64 {
	g := []int{0, 1, 2}
	var position, last, answer int64
	i, n := int64(1), int64(1)
	// G(i) = v for a run of G(v) successive indices i.
	for v := 1; n < limit; v++ {
		if v == len(g) {
			g = append(g, 1+g[v-g[g[v-1]]])
		}
		for r := 0; r < g[v]; r++ {
			end := position + i*int64(v)
			for n < limit && n*n*n <= end {
				answer += last + (n*n*n-position+i-1)/i
				n++
			}
			position = end
			last += int64(v)
			i++
		}
	}
	return answer
}
func main() { fmt.Println(solve(1000000)) }
