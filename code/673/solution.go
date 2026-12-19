package main

import (
	"bufio"
	"fmt"
	"os"
)

func solve(n int) int64 {
	edges := make([][2]int, n+1)
	for c, name := range []string{"0673_beds.txt", "0673_desks.txt"} {
		f, err := os.Open(name)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			var x, y int
			if _, err := fmt.Sscanf(scanner.Text(), "%d,%d", &x, &y); err != nil {
				panic(err)
			}
			edges[x][c], edges[y][c] = y, x
		}
		if err := scanner.Err(); err != nil {
			panic(err)
		}
	}
	copies := map[[3]int]int64{}
	seen := make([]bool, n+1)
	ans := int64(1)
	for s := 1; s <= n; s++ {
		if seen[s] {
			continue
		}
		stack := []int{s}
		size := 0
		var degree [2]int
		for len(stack) > 0 {
			x := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if seen[x] {
				continue
			}
			seen[x] = true
			size++
			for c, y := range edges[x] {
				if y != 0 {
					degree[c]++
					stack = append(stack, y)
				}
			}
		}
		key := [3]int{size, degree[0], degree[1]}
		copies[key]++
		ways := 2 - size%2
		if degree[0]+degree[1] == 2*size {
			ways = size
		}
		ans = ans * copies[key] * int64(ways) % 999999937
	}
	return ans
}
func main() { fmt.Println(solve(500)) }
