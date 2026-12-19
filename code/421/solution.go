package main

import "fmt"

func power(a, e, mod int64) int64 {
	r := int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			r = r * a % mod
		}
		a = a * a % mod
	}
	return r
}

func contribution(p, n int64) int64 {
	d := 1
	if p%3 == 1 {
		d *= 3
	}
	if p%5 == 1 {
		d *= 5
	}
	g := int64(1)
	if d > 1 {
		for a := int64(2); ; a++ {
			g = power(a, (p-1)/int64(d), p)
			if g != 1 && (d != 15 || power(g, 3, p) != 1 && power(g, 5, p) != 1) {
				break
			}
		}
	}
	var count int64
	x := int64(1)
	for i := 0; i < d; i++ {
		count += (n + x) / p
		x = x * g % p
	}
	return p * count
}

func main() {
	const limit = 100000000
	composite := make([]bool, limit+1)
	var sum int64
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		if p <= limit/p {
			for j := p * p; j <= limit; j += p {
				composite[j] = true
			}
		}
		sum += contribution(int64(p), 100000000000)
	}
	fmt.Println(sum)
}
