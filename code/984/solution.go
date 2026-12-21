package main

import (
	"fmt"
)

const mod = 1000000007

func smaller(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func boxes(w, h int) int {
	if h < 3 {
		if w == 1 {
			return 1
		}
		return 0
	}
	if w == 3 {
		return 0
	}
	if w == 4 {
		return []int{9, 40}[h-3]
	}
	if w == 5 {
		return []int{27, 78, 136}[h-3]
	}
	total := 0
	for a := 0; a < h; a++ {
		for c := 0; c < h; c++ {
			total += smaller(w-a, h-c) * smaller(h-a, w-c)
		}
	}
	if w-h <= 2 {
		total -= 18 - 8*(w-h)
	}
	return total
}
func small(n int) int {
	total := 0
	for w := 1; w <= n; w++ {
		for h := 1; h <= w; h++ {
			ways := boxes(w, h) * (n - w + 1) * (n - h + 1)
			if w != h {
				ways *= 2
			}
			total += ways
		}
	}
	return total
}
func solve(n int) int {
	if n < 6 {
		return small(n)
	}
	start := 6 + n%2
	var values [9]int
	inv := [10]int{0, 1}
	for i := 2; i <= 9; i++ {
		inv[i] = mod - (mod/i)*inv[mod%i]%mod
	}
	for i := range values {
		values[i] = small(start+2*i) % mod
	}
	x, choose, total := (n-start)/2%mod, 1, 0
	for i := 0; i < 9; i++ {
		total = (total + choose*values[0]) % mod
		for j := 0; j < 8-i; j++ {
			values[j] = (values[j+1] + mod - values[j]) % mod
		}
		choose = choose * (x + mod - i) % mod * inv[i+1] % mod
	}
	return total
}

func main() {
	fmt.Println(solve(1000000000000000000))
}
