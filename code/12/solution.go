package main

import "fmt"

func divisorCount(n int) int {
	count := 1
	for d := 2; d*d <= n; {
		exponent := 0
		for n%d == 0 {
			n /= d
			exponent++
		}
		count *= exponent + 1
		if d == 2 {
			d++
		} else {
			d += 2
		}
	}
	if n > 1 {
		count *= 2
	}
	return count
}

func main() {
	left := 1 // The right factor becomes the next left factor.
	for n := 1; ; n++ {
		b := n + 1
		if b%2 == 0 {
			b /= 2
		}
		right := divisorCount(b)
		if left*right > 500 {
			fmt.Println(int64(n) * int64(n+1) / 2)
			return
		}
		left = right
	}
}
