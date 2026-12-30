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
		length, step := int64(g[v]), int64(v)
		end := position + step*length*(2*i+length-1)/2
		for n < limit && n*n*n <= end {
			offset := n*n*n - position - 1
			// Assuming all groups have size i*v overshoots by at most one group.
			skip := offset / (i * step)
			used := step * skip * (2*i + skip - 1) / 2
			if used > offset {
				skip--
				used -= step * (i + skip)
			}
			answer += last + skip*step + 1 + (offset-used)/(i+skip)
			n++
		}
		position = end
		last += step * length
		i += length
	}
	return answer
}
func main() { fmt.Println(solve(1000000)) }
