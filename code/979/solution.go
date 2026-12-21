package main

import (
	"fmt"
)

func solve(half int) int64 {
	graph := make([][]int, 8)
	link := func(u, v int) { graph[u] = append(graph[u], v); graph[v] = append(graph[v], u) }
	for i := 1; i <= 7; i++ {
		link(0, i)
	}
	first := 1
	for depth := 1; depth < half; depth++ {
		end := len(graph)
		for i := first; i < end; i++ {
			next := i + 1
			if next == end {
				next = first
			}
			link(i, next)
		}
		for i := first; i < end; i++ {
			next := i + 1
			if next == end {
				next = first
			}
			parents := len(graph[i]) - 2
			if i != first {
				parents--
			}
			for j := 0; j < 3-parents; j++ {
				graph = append(graph, nil)
				link(i, len(graph)-1)
			}
			graph = append(graph, nil)
			link(i, len(graph)-1)
			link(next, len(graph)-1)
		}
		first = end
	}
	ways := make([]int64, len(graph))
	ways[0] = 1
	for step := 0; step < half; step++ {
		next := make([]int64, len(graph))
		for i, count := range ways {
			if count != 0 {
				for _, v := range graph[i] {
					next[v] += count
				}
			}
		}
		ways = next
	}
	var total int64
	for _, v := range ways {
		total += v * v
	}
	return total
}

func main() {
	fmt.Println(solve(10))
}
