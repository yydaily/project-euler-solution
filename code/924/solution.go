package main

import (
	"fmt"
)

const mod int64 = 1000000007
const period = 15625000

func delta(x int64, width int) int64 {
	var d [11]int64
	for i := 0; i < width; i++ {
		d[i] = x % 10
		x /= 10
		if i == 0 || d[i] >= d[i-1] {
			continue
		}
		j := 0
		for d[j] <= d[i] {
			j++
		}
		diff := d[j] - d[i]
		for k := 0; k < i; k++ {
			v := d[k]
			if k == j {
				v = d[i]
			}
			diff = diff*10 + v - d[i-1-k]
		}
		return diff
	}
	return -1
}

func residues(x, n int64) int64 {
	seen := make(map[int64]int64)
	prefix := []int64{0}
	for count := int64(0); count < n; count++ {
		if start, ok := seen[x]; ok {
			length := count - start
			cycles, rem := (n-start)/length, (n-start)%length
			return (prefix[start+rem] + cycles%mod*(prefix[count]-prefix[start])) % mod
		}
		seen[x] = count
		prefix = append(prefix, (prefix[count]+x)%mod)
		x = (x*x + 2) % mod
	}
	return prefix[n]
}

func solve(n int64) int64 {
	var total, x int64
	for i := int64(1); i <= 5 && i <= n; i++ {
		x = x*x + 2
		width := 1
		for t := x; t >= 10; t /= 10 {
			width++
		}
		if diff := delta(x, width); diff >= 0 {
			total += x + diff
		}
	}
	if n <= 5 {
		return total
	}
	n -= 5
	total += residues((x*x+2)%mod, n)
	start, rem := x, n%period
	var block, partial int64
	for i := int64(1); i <= period; i++ {
		low := x % 1000000
		x = (low*(2*x-low) + 2) % 100000000000
		diff := delta(x, 11)
		if diff < 0 {
			panic("unresolved pivot")
		}
		block += diff
		if i == rem {
			partial = block
		}
	}
	if x != start {
		panic("invalid period")
	}
	return (total + mod + (n/period)%mod*(block%mod) + partial) % mod
}

func main() {
	fmt.Println(solve(10000000000000000))
}
