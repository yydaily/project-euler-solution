package main

import "fmt"

func main() {
	for limit := 16; ; limit *= 2 {
		composite := make([]bool, limit+1)
		ways := make([]int64, limit+1)
		ways[0] = 1
		for p := 2; p <= limit; p++ {
			if composite[p] {
				continue
			}
			for m := p * p; m <= limit; m += p {
				composite[m] = true
			}
			for sum := p; sum <= limit; sum++ {
				ways[sum] += ways[sum-p]
			}
		}

		for n := 2; n <= limit; n++ {
			if ways[n] > 5000 {
				fmt.Println(n)
				return
			}
		}
	}
}
