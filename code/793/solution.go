package main

import (
	"fmt"
	"sort"
)

func solve(n int) int64 {
	a := make([]int64, n)
	a[0] = 290797
	for i := 1; i < n; i++ {
		a[i] = a[i-1] * a[i-1] % 50515093
	}
	sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
	rank := (int64(n)*int64(n-1)/2 + 1) / 2
	low, high := a[0]*a[1], a[n-2]*a[n-1]
	for low < high {
		mid, count := (low+high)/2, int64(0)
		j := n - 1
		for i := 0; i < j; i++ {
			for j > i && a[i]*a[j] > mid {
				j--
			}
			count += int64(j - i)
		}
		if count >= rank {
			high = mid
		} else {
			low = mid + 1
		}
	}
	return low
}

func main() {
	fmt.Println(solve(1000003))
}
