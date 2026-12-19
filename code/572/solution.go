package main

import (
	"fmt"
)

type pair struct{ x, y int }

func solve(n int) int64 {
	pairs := make([][]pair, n+2)
	for u := 0; u <= n; u++ {
		for v := 0; v <= n && u*v <= n+1; v++ {
			d := u * v
			pairs[d] = append(pairs[d], pair{u, v})
		}
	}
	total := int64(2)
	for a := -n; a <= 0; a++ {
		for b := a; b <= (1-a)/2; b++ {
			c := 1 - a - b
			if c > n+1 {
				continue
			}
			ranks := 0
			if c <= n {
				ranks++
			}
			if a >= 1-n {
				ranks++
			}
			ways := 6 * ranks
			if a == b || b == c {
				ways /= 2
			}
			for _, i := range pairs[-a] {
				for _, j := range pairs[max(b, -b)] {
					if i.x*j.y > n || j.x*i.y > n {
						continue
					}
					weight := ways
					if i.x+i.y != 0 {
						weight *= 2
					}
					if j.x+j.y != 0 {
						weight *= 2
					}
					for _, k := range pairs[c] {
						if max(i.x, j.x)*k.y <= n && k.x*max(i.y, j.y) <= n {
							total += int64(weight)
						}
					}
				}
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(200)) }
