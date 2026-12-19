package main

import (
	"fmt"
	"math"
)

func main() {
	// Integrating the two regions split by x = 1/2 gives this closed form.
	probability := (1 + math.E*(14-5*math.E)) / 4
	fmt.Printf("%.10f\n", probability)
}
