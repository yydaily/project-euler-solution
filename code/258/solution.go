package main

import "fmt"

const n = 2000
const mod = 20092010

func main() {
	var a [n]int64
	a[0] = 1
	const target = 1000000000000000000
	for bit := int64(1) << 59; bit > 0; bit >>= 1 {
		var c [2 * n]int64
		for i, x := range a[:] {
			if x == 0 { // Early powers are sparse.
				continue
			}
			c[2*i] += x * x
			for j := 0; j < i; j++ {
				c[i+j] += 2 * x * a[j]
			}
		}
		// x^n = x + 1. Each high term reduces in one step.
		for i := n; i < 2*n-1; i++ {
			c[i-n] += c[i]
			c[i-n+1] += c[i]
		}
		for i := range a {
			a[i] = c[i] % mod
		}
		if target&bit != 0 {
			last := a[n-1]
			copy(a[1:], a[:n-1])
			a[0] = last
			a[1] = (a[1] + last) % mod
		}
	}
	var sum int64
	for _, v := range a {
		sum += v
	}
	fmt.Println(sum % mod)
}
