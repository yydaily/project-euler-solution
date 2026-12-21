package main

import (
	"fmt"
)

const mod int64 = 1000000007

type block struct{ length, count, sum, squares int64 }

func join(a, b block) block {
	x := a.length % mod
	return block{a.length + b.length, (a.count + b.count) % mod, (a.sum + b.sum + x*b.count) % mod, (a.squares + b.squares + 2*x*b.sum + x*x%mod*b.count) % mod}
}

func solve() int64 {
	remaining := int64(10000000000000001)
	blocks := []block{{1, 0, 0, 0}, {2, 1, 1, 1}, {4, 2, 4, 10}}
	for blocks[len(blocks)-1].length < remaining {
		k := len(blocks)
		blocks = append(blocks, join(join(blocks[k-1], blocks[k-2]), blocks[k-3]))
	}
	var result block
	for k := len(blocks) - 1; k >= 0; k-- {
		b := blocks[k]
		if b.length > remaining {
			continue
		}
		result = join(result, b)
		remaining -= b.length
	}
	return result.squares
}

func main() {
	fmt.Println(solve())
}
