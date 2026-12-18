package main

import "fmt"

const mod = 40353607 // 7^9

func geometric(base, count int64) int64 {
	total, block, factor := int64(0), int64(1), base
	for count > 0 {
		if count%2 == 1 {
			total = (total*factor + block) % mod
		}
		block = block * (factor + 1) % mod
		factor = factor * factor % mod
		count /= 2
	}
	return total
}

func solve(last int64) int64 {
	count := last + 1
	return (geometric(4, count) - geometric(3, count) + 2*geometric(2, count) + mod) % mod
}

func main() { fmt.Println(solve(1000000000000000000)) }
