package main

import "fmt"

const mod = 1_000_000_000_000_000_000

func index(x, y int) int { return x*(x+1)/2 + y }

func successor(x, y, b int) int {
	if y == 0 {
		a := max(x-1, b-x)
		return index(a, b-1-a)
	}
	u, v := min(x, b-x), min(y-1, b-1-y)
	return index(b-1-min(u, v), max(b-u, b-2-v)-max(u, v))
}

func total(b int) int64 {
	size := index(b, 0)
	next, steps := make([]int, size), make([]int, size)
	for x := 1; x < b; x++ {
		for y := 0; y <= x; y++ {
			i := index(x, y)
			next[i] = successor(x, y, b)
			if next[i] == i {
				steps[i] = 1
			}
		}
	}
	sum := int64(-1)
	for x := 1; x < b; x++ {
		for y := 0; y <= x; y++ {
			i := index(x, y)
			j, length := i, 0
			for steps[j] == 0 {
				j = next[j]
				length++
			}
			length += steps[j]
			for j = i; steps[j] == 0; j = next[j] {
				steps[j] = length
				length--
			}
			weight := 120*y*(x-y) - 20
			if x == y {
				weight = 30*x - 10
			}
			if y == 0 {
				weight = 20*x - 10
			}
			sum = (sum + int64(weight)*int64(b-x)*int64(steps[i])) % mod
		}
	}
	return sum
}

func main() {
	var answer int64
	for k := 2; k <= 300; k++ {
		answer = (answer + total(6*k+3)) % mod
	}
	fmt.Println(answer)
}
