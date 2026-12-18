package main

import "fmt"

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func solve(limit int64) int64 {
	count := limit / 3 // Equilateral triangles.
	for k := int64(1); k <= 2; k++ {
		bound := k * (k + 1) * limit
		for n := int64(1); 2*(k+2)*n*n <= bound; n++ {
			for m := n + 1; m*m <= (k+1)*n*n; m++ {
				p := (m + n) * (m + (k+1)*n)
				if p > bound {
					break
				}
				if gcd(m, n) != 1 {
					continue
				}
				common := gcd(m, k+1)
				if k == 2 && (m+n)%2 == 0 {
					common *= 2
				}
				count += limit / (p / common)
			}
		}
	}
	return count
}

func main() { fmt.Println(solve(100000000)) }
