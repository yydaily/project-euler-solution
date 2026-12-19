package main

import (
	"fmt"
	"math/big"
	"strconv"
)

func lengths(n, base, step int64) []int {
	var result []int
	for ; n > 0; n /= base {
		count := 0
		for x := n; x > 0; x /= step {
			count++
		}
		result = append(result, count)
	}
	return result
}

func count(n int64) *big.Int {
	rows, cols := lengths(n, 2, 3), lengths(n, 3, 2)
	hooks := big.NewInt(1)
	var cells int64
	for i, width := range rows {
		for j := 0; j < width; j++ {
			hooks.Mul(hooks, big.NewInt(int64(width-j+cols[j]-i-1)))
			cells++
		}
	}
	return new(big.Int).Quo(new(big.Int).MulRange(1, cells), hooks)
}

func main() {
	s := count(1000000000000000000).String()
	top, _ := strconv.ParseInt(s[:11], 10, 64)
	if s[11] >= '5' {
		top++
	}
	t := strconv.FormatInt(top, 10)
	fmt.Printf("%s.%se%d\n", t[:1], t[1:11], len(s)-1+len(t)-11)
}
