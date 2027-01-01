package main

import (
	"fmt"
)

func solve(n int) int {
	digits := []byte{6, 2, 5, 5, 4, 5, 6, 3, 7, 6}
	product := make([]byte, n+1)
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
		if int(c) > largest {
			largest = int(c)
		}
	}
	groups := make([][]int, largest+1)
	total := 0
	for i := 1; i <= n; i++ {
		value := int(product[i])
		for c := 2; 2*c+2 < value; c++ {
			for _, a := range groups[c] {
				value = min(value, c+2+int(product[i-a]))
			}
		}
		if value == int(product[i]) && 2*value+2 < largest {
			groups[value] = append(groups[value], i)
		}
		product[i] = byte(value)
		total += value
	}
	return total
}

func main() {
	fmt.Println(solve(1000000))
}
