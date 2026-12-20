package main

import (
	"fmt"
)

func solve(n int) float64 {
	size := n + 1
	dp := make([]float64, size*size)
	dp[n*size] = 1
	for r := n; r > 1; r-- {
		next := make([]float64, size*size)
		for pairs := 0; pairs <= r; pairs++ {
			for singles := 0; singles+pairs <= r; singles++ {
				prob := dp[pairs*size+singles]
				if prob == 0 {
					continue
				}
				for own, people := range []int{r - pairs - singles, singles, pairs} {
					if people == 0 {
						continue
					}
					a, b := pairs, singles
					if own == 2 {
						a--
					} else if own == 1 {
						b--
					}
					eligible := 2*r - own
					c := eligible - 2*a - b
					unit := prob * float64(people) / float64(r) * 2 / float64(eligible*(eligible-1))
					index := a*size + b
					next[index] += unit * float64(c*(c-1)/2)
					if b > 0 {
						next[index-1] += unit * float64(b*c)
					}
					if b > 1 {
						next[index-2] += unit * float64(b*(b-1)/2)
					}
					if a > 0 {
						next[index-size+1] += unit * float64(2*a*c)
						next[index-size] += unit * float64(a*(1+2*b))
					}
					if a > 1 {
						next[index-2*size+2] += unit * float64(2*a*(a-1))
					}
				}
			}
		}
		dp = next
	}
	return 1 - dp[0]
}
func main() { fmt.Printf("%.10f\n", solve(100)) }
