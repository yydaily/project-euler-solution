package main

import (
	"fmt"
)

func solve(n int) int {
	digits := []int{6, 2, 5, 5, 4, 5, 6, 3, 7, 6}
	product := make([]int, n+1)
	for i := 1; i <= n; i++ {
		product[i] = product[i/10] + digits[i%10]
	}
	for i := 2; i <= n/2; i++ {
		for j := 2; j <= i && j <= n/i; j++ {
			if v := product[i] + product[j] + 2; v < product[i*j] {
				product[i*j] = v
			}
		}
	}
	largest := 0
	for _, c := range product {
		if c > largest {
			largest = c
		}
	}
	order := []int{}
	for c := 2; 2*c+2 < largest; c++ {
		for i, cost := range product {
			if cost == c {
				order = append(order, i)
			}
		}
	}
	total := 0
	best := make([]int, n+1)
	for i := 1; i <= n; i++ {
		value := product[i]
		for _, a := range order {
			cost := product[a]
			if 2*cost+2 >= value {
				break
			}
			if a < i && cost+2+best[i-a] < value {
				value = cost + 2 + best[i-a]
			}
		}
		best[i] = value
		total += value
	}
	return total
}

func main() {
	fmt.Println(solve(1000000))
}
