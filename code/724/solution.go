package main

import (
	"fmt"
	"math"
)

func expected(n int) float64 {
	var h, h2 float64
	if n < 1000 {
		for i := 1; i <= n; i++ {
			h += 1 / float64(i)
			h2 += 1 / float64(i*i)
		}
	} else {
		x := 1 / float64(n)
		h = math.Log(float64(n)) + 0.5772156649015328606 + x/2 - x*x/12
		h2 = math.Pi*math.Pi/6 - x + x*x/2 - x*x*x/6
	}
	return float64(n) * (h*h + h2) / 2
}
func main() { fmt.Println(int64(math.Round(expected(100_000_000)))) }
