package main

import (
	"fmt"
	"math/bits"
)

func factorialTwos(n int64) int64 { return n - int64(bits.OnesCount64(uint64(n))) }
func solve(n int64) int64 {
	return 904961*factorialTwos((n+1)/2) + factorialTwos(n/2)
}
func main() { fmt.Println(solve(1000000000000)) }
