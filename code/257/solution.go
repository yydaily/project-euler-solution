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
			// Mark differences m - n sharing a prime factor with n.
			blocked := make([]bool, n)
			remaining := n
			for p := int64(2); remaining > 1; p++ {
				if p*p > remaining {
					p = remaining
				}
				if remaining%p != 0 {
					continue
				}
				for d := p; d < n; d += p {
					blocked[d] = true
				}
				for remaining%p == 0 {
					remaining /= p
				}
			}
			// The reduction factor is constant within each residue class modulo 6.
			for first := n + 1; first <= n+6; first++ {
				if gcd(first, gcd(n, 6)) != 1 {
					continue
				}
				common := gcd(first, k+1)
				if k == 2 && (first+n)%2 == 0 {
					common *= 2
				}
				cap := common * limit
				for m := first; m*m <= (k+1)*n*n; m += 6 {
					p := (m + n) * (m + (k+1)*n)
					if p > cap {
						break
					}
					if !blocked[m-n] {
						count += cap / p
					}
				}
			}
		}
	}
	return count
}

func main() { fmt.Println(solve(100000000)) }
