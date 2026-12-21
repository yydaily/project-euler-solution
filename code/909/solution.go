package main

import (
	"fmt"
)

const mod int64 = 1000000000

func f(x int64) int64 { return x * (x + 1) % mod }

func h(x int64) int64 { return f(f(x * f(x) % mod)) }

func solve() int64 { return h(h(1)) }

func main() {
	fmt.Println(solve())
}
