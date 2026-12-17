package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func maximumSaving(graph [][]int) int {
	n := len(graph)
	saving := 0
	cost := make([]int, n)
	used := make([]bool, n)
	for i, row := range graph {
		cost[i] = math.MaxInt
		for _, w := range row[:i] {
			saving += w
		}
	}
	// Prim's algorithm: cost[v] is the cheapest edge from the tree to v.
	cost[0] = 0
	for range graph {
		u := -1
		for v := range graph {
			if !used[v] && (u < 0 || cost[v] < cost[u]) {
				u = v
			}
		}
		if cost[u] == math.MaxInt {
			panic("disconnected network")
		}
		used[u] = true
		saving -= cost[u]
		for v, w := range graph[u] {
			if !used[v] && w > 0 && w < cost[v] {
				cost[v] = w
			}
		}
	}
	return saving
}

func main() {
	file, err := os.Open("in")
	if err != nil {
		file, err = os.Open("code/107/in")
	}
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var graph [][]int
	rows := bufio.NewScanner(file)
	normalize := strings.NewReplacer(",", " ", "-", "0")
	for rows.Scan() {
		fields := strings.Fields(normalize.Replace(rows.Text()))
		if len(fields) <= 1 {
			continue
		} // Skip the optional size header.
		row := make([]int, len(fields))
		for j, field := range fields {
			row[j], err = strconv.Atoi(field)
			if err != nil {
				panic(err)
			}
		}
		graph = append(graph, row)
	}
	if err := rows.Err(); err != nil {
		panic(err)
	}
	fmt.Println(maximumSaving(graph))
}
