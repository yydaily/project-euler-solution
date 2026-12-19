package main

import (
	"fmt"
	"math"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func count(limit int) int64 {
	capTrace := 2*limit - 1
	largest := int(math.Sqrt(float64(capTrace / 5)))
	bound := largest * largest / 4
	divisors := make([]int, bound+1)
	for d := 1; d <= bound; d++ {
		for i := d; i <= bound; i += d {
			divisors[i]++
		}
	}
	var total int64
	prefix := make([]int, largest+1)
	for g := 2; g <= largest; g++ {
		weight := 0
		prefix[0] = 0
		for t := g % 2; t < g; t += 2 {
			ways := divisors[(g*g-t*t)/4]
			if t != 0 {
				ways *= 2
			}
			weight += ways
			prefix[t], prefix[t+1] = weight, weight
		}
		radius := capTrace / (g * g)
		step := 1 + g%2
		for a := 1; 2*a*a <= radius; a += step {
			for b := a + step; a*a+b*b <= radius; b += step {
				if gcd(a, b) == 1 {
					total += int64(prefix[(g*a-1)/b])
				}
			}
		}
	}
	return total
}

func main() { fmt.Println(count(10_000_000)) }
