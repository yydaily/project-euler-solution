package main

import "fmt"

func main() {
	const mod = 1000000000
	// Count 19-digit strings, allowing leading zeros.
	ways := []int64{1}
	for length := 1; length <= 19; length++ {
		next := make([]int64, 81*length+1)
		for digit := 0; digit <= 9; digit++ {
			square := digit * digit
			for s, count := range ways {
				next[s+square] = (next[s+square] + count) % mod
			}
		}
		ways = next
	}

	// Every position has the same digit sum as the units position.
	var units int64
	for root := 1; root*root <= 20*81; root++ {
		for digit := 1; digit <= 9; digit++ {
			rest := root*root - digit*digit
			if rest >= 0 && rest < len(ways) {
				units += int64(digit) * ways[rest]
			}
		}
	}
	fmt.Printf("%09d\n", units%mod*111111111%mod)
}
