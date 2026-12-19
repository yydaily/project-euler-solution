package main

import (
	"fmt"
	"math"
	"strings"
)

func squares(n float64) float64 { return n * (n + 1) * (2*n + 1) / 6 }

func solve(limit int64) float64 {
	n, m := float64(limit), float64((limit+1)/2)
	h := 0.0
	if limit < 10000 {
		for k := (limit+1)/2 + 1; k <= limit; k++ {
			h += 1 / float64(k)
		}
	} else {
		// Difference H(n)-H(m), with error O(m^-4).
		h = math.Log(n/m) + (1/n-1/m)/2 + (1/(m*m)-1/(n*n))/12
	}
	linear := (n - m) * (n + m + 1) / 2
	return (squares(m)-m)/6 + 5*(squares(n)-squares(m))/6 -
		(2*n+1)*linear + (9*n*(n+1)+1)*(n-m)/6 - squares(n)*h
}

func main() {
	s := fmt.Sprintf("%.9e", solve(100000000000))
	fmt.Println(strings.Replace(s, "e+", "e", 1))
}
