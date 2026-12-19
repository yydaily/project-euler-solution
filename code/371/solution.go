package main

import "fmt"

func main() {
	// seen and unseen distinguish whether 500 has already appeared.
	seen, unseen := 0.0, 0.0
	for k := 499; k >= 0; k-- {
		fresh, change := float64(998-2*k), float64(999-k)
		seen = (1000 + fresh*seen) / change
		unseen = (1000 + fresh*unseen + seen) / change
	}
	fmt.Printf("%.8f\n", unseen)
}
