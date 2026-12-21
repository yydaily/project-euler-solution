package main

import (
	"fmt"
	"math/big"
)

const mod int64 = 1405695061
const limit int64 = 1000000000000000000

func visit(k int, row []int64, sum *big.Int, seen map[int64]bool) {
	seen[row[len(row)-1]] = true
	first := 0
	if len(row) < k {
		first = -1
	}
	for i := first; i < len(row)-1; i++ {
		x := big.NewInt(1)
		if i >= 0 {
			x.SetInt64(row[i])
		}
		rest := new(big.Int).Sub(sum, new(big.Int).Mul(x, x))
		y := new(big.Int).Quo(rest, x)
		if !y.IsInt64() || y.Int64() > limit {
			continue
		}
		child := make([]int64, 0, len(row)+1)
		for j, v := range row {
			if i != j {
				child = append(child, v)
			}
		}
		child = append(child, y.Int64())
		visit(k, child, rest.Add(rest, y.Mul(y, y)), seen)
	}
}

func cutoff(top int64, depth int) int64 {
	lo, hi := int64(2), top+1
	for hi-lo > 1 {
		k := (lo + hi) / 2
		a, b := int64(1), k-1
		for r := 1; r < depth; r++ {
			if b > (limit+a)/k {
				b = limit + 1
				break
			}
			a, b = b, k*b-a
		}
		if b <= limit {
			lo = k
		} else {
			hi = k
		}
	}
	return lo
}

func prefix(k int64, depth int) int64 {
	k %= mod
	s := k * (k + 1) / 2 % mod
	if depth == 1 {
		return s
	}
	if depth == 2 {
		return (k*(k+1)%mod*(2*k+1)%mod*1171412551 - k) % mod
	}
	return (s*s - 2*s) % mod
}

func solve() int64 {
	bounds := [5]int64{limit, limit}
	for d := 2; d <= 3; d++ {
		bounds[d] = cutoff(bounds[d-1], d)
	}
	root := int64(1)
	for (root+1)*(root+1)*(root+1)*(root+1) <= limit {
		root++
	}
	bounds[4] = root + 2
	var total int64
	for k := int64(3); k <= bounds[4]; k++ {
		seen := map[int64]bool{1: true}
		visit(int(k), []int64{k - 1}, big.NewInt(k*(k-1)), seen)
		for x := range seen {
			total = (total + x) % mod
		}
	}
	for d := 1; d <= 3; d++ {
		total = (total + prefix(bounds[d], d) - prefix(bounds[d+1], d)) % mod
	}
	return (total + mod) % mod
}

func main() {
	fmt.Println(solve())
}
