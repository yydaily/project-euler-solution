package main

import (
	"fmt"
	"math"
)

func expected(x float64) float64 {
	return 1 + (2.0/3)*math.Log(x) - (2.0/9)*(1-1/(x*x*x))
}

func main() { fmt.Printf("%.10f\n", expected(40)) }
