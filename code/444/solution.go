package main

import (
	"fmt"
	"math"
	"strings"
)

func main() {
	const n, k = 1e14, 20
	const gamma = 0.57721566490153286
	h := math.Log(n+k) + gamma + 0.5/(n+k)
	choose := 1.0
	for i := 1; i <= k; i++ {
		choose *= (n + float64(i)) / float64(i)
		h -= 1.0 / float64(i)
	}
	fmt.Println(strings.Replace(fmt.Sprintf("%.9e", choose*h), "e+", "e", 1))
}
