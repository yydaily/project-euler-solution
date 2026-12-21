package main

import (
	"fmt"
)

func power(a, e, p int) int {
	v := 1
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			v = v * a % p
		}
		a = a * a % p
	}
	return v
}
func periodic(p int) int {
	size := (p - 1) / 5
	root := 1
	for b := 2; root == 1; b++ {
		root = power(b, size, p)
	}
	z := [5]int{1}
	next := [5]int{}
	for i := 1; i < 5; i++ {
		z[i] = z[i-1] * root % p
	}
	for i := 0; i < 5; i++ {
		target := z[i] * power(z[i]+1, size, p) % p
		for z[next[i]] != target {
			next[i]++
		}
	}
	answer := 1
	for i := 0; i < 5; i++ {
		j := next[i]
		for t := 1; t < 5 && j != i; t++ {
			j = next[j]
		}
		if j == i {
			answer += size
		}
	}
	return answer
}
func solve(n int) int {
	composite := make([]bool, n+1)
	for i := 2; i*i <= n; i++ {
		if !composite[i] {
			for j := i * i; j <= n; j += i {
				composite[j] = true
			}
		}
	}
	total := 0
	for p := 11; p <= n; p += 10 {
		if !composite[p] {
			total += periodic(p)
		}
	}
	return total
}

func main() {
	fmt.Println(solve(100000000))
}
