package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func count(limit int) int64 {
	heights := make([][]int, limit)
	for m := 2; m*m < limit; m++ {
		for n := 1 + m%2; n < m; n += 2 {
			c := m*m + n*n
			if c >= limit {
				break
			}
			if gcd(m, n) != 1 {
				continue
			}
			a, b := m*m-n*n, 2*m*n
			for k := 1; k*c < limit; k++ {
				heights[k*a] = append(heights[k*a], k*b)
				heights[k*b] = append(heights[k*b], k*a)
			}
		}
	}
	var result int64
	for _, group := range heights {
		for i, a := range group {
			for _, b := range group[:i] {
				if int64(a)*int64(b)%int64(a+b) == 0 {
					result++
				}
			}
		}
	}
	return result
}

func main() { fmt.Println(count(1000000)) }
