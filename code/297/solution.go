package main

import "fmt"

func total(limit int64) int64 {
	// sums[i] counts terms in all representations below fib[i].
	fib, sums := []int64{1, 2}, []int64{0, 1}
	for i := 1; fib[i] < limit; i++ {
		sums = append(sums, sums[i]+sums[i-1]+fib[i-1])
		fib = append(fib, fib[i]+fib[i-1])
	}
	var result int64
	for i := len(fib) - 1; i >= 0; i-- {
		if fib[i] <= limit {
			limit -= fib[i]
			result += sums[i] + limit
		}
	}
	return result
}

func main() { fmt.Println(total(100000000000000000)) }
