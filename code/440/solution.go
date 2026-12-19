package main

import "fmt"

func main() {
	const limit, block, mod = 2000, 1 << 15, 987898789
	const period = mod - 1
	var low [block + 2]int64
	low[1] = 1
	for i := 2; i <= block+1; i++ {
		low[i] = (10*low[i-1] + low[i-2]) % mod
	}
	var high, next [period/block + 1]int64
	next[0] = 1
	for i := 1; i <= period/block; i++ {
		a, b := high[i-1], next[i-1]
		high[i] = (a*low[block-1] + b*low[block]) % mod
		next[i] = (a*low[block] + b*low[block+1]) % mod
	}
	var ways [limit + 1]int64
	mixed := int64(limit * limit)
	for d := limit; d >= 1; d-- {
		odd := int64((limit/d + 1) / 2)
		ways[d] = odd * odd
		for j := 3 * d; j <= limit; j += 2 * d {
			ways[d] -= ways[j]
		}
		mixed -= ways[d]
	}
	total := mixed * (10*((limit+1)/2) + limit/2)
	for c := int64(1); c <= limit; c++ {
		power := int64(1)
		for d := 1; d <= limit; d++ {
			power = power * c % period
			i, j := power/block, power%block
			term := (high[i]*low[j] + next[i]*low[j+1]) % mod
			total += ways[d] * term % mod
		}
	}
	fmt.Println(total % mod)
}
