package main

import "fmt"

func main() {
	const rings = 100_000
	const limit = 12*rings + 5
	prime := make([]bool, limit+1)
	for n := 2; n <= limit; n++ {
		prime[n] = true
	}
	for p := 2; p*p <= limit; p++ {
		if prime[p] {
			for n := p * p; n <= limit; n += p {
				prime[n] = false
			}
		}
	}

	count := 2 // Tiles 1 and 2
	for r := 2; r <= rings; r++ {
		x := 6 * r
		if !prime[x-1] {
			continue
		}
		if prime[x+1] && prime[2*x+5] {
			count++
			if count == 2000 {
				fmt.Println(3*int64(r)*int64(r-1) + 2)
				return
			}
		}
		if prime[x+5] && prime[2*x-7] {
			count++
			if count == 2000 {
				fmt.Println(3*int64(r)*int64(r+1) + 1)
				return
			}
		}
	}
	panic("Increase the ring limit")
}
