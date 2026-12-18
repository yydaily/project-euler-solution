package main

import (
	"fmt"
	"math"
)

func gap(a, b int) float64 {
	return math.Sqrt(float64(200 * (a + b - 50)))
}

func main() {
	// The even and odd chains meet at 30 and 31, with 50 and 49 at the ends.
	length := 50 + 49 + gap(30, 31)
	for r := 30; r <= 48; r++ {
		length += gap(r, r+2)
	}
	fmt.Println(int64(math.Round(1000 * length)))
}
