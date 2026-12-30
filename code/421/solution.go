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
	// Index i represents the odd number 2*i + 1.
	composite := make([]bool, (limit+1)/2)
	for p := 3; p*p <= limit; p += 2 {
		if !composite[p/2] {
			for i := p * p / 2; i < len(composite); i += p {
				composite[i] = true
			}
		}
	}
	sum := contribution(2, 100000000000)
	for p := 3; p <= limit; p += 2 {
		if !composite[p/2] {
			sum += contribution(int64(p), 100000000000)
		}
	}
	fmt.Println(sum)
}
