package main

import "fmt"

const mod int64 = 982451653

func solve(n int64) int64 {
	// Block k starts at 2 + ... + (k+1). fact = (k+1)!.
	var total, k, start, fact, omitted int64 = 1, 1, 2, 2, 1
	for start+k+1 <= n {
		omitted = ((k+2)*omitted + fact) % mod
		special := fact * ((mod + 1) / 2) % mod * (k + 3) % mod
		total = (total + k*(omitted+special)) % mod
		fact = fact * (k + 2) % mod
		start += k + 2
		k++
	}
	if start <= n {
		// Sum products omitting one j in [cut, k+2] without any division.
		cut := k + 2 - (n - start)
		var product, partial int64 = 1, 0
		for j := int64(2); j <= k+2; j++ {
			partial *= j
			if j >= cut {
				partial += product
			}
			partial %= mod
			product = product * j % mod
		}
		total = (total + k*partial) % mod
	}
	return total
}

func main() { fmt.Println(solve(100_000_000_000_000)) }
