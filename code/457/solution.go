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

func root13(p int64) int64 {
	q, s := p-1, 0
	for q%2 == 0 {
		q /= 2
		s++
	}
	r := power(13, (q+1)/2, p)
	if s == 1 {
		return r
	}
	z := int64(2)
	for power(z, (p-1)/2, p) == 1 {
		z++
	}
	c, t := power(z, q, p), power(13, q, p)
	for t != 1 {
		i := 0
		for v := t; v != 1; v = v * v % p {
			i++
		}
		b := power(c, 1<<(s-i-1), p)
		r = r * b % p
		c = b * b % p
		t = t * c % p
		s = i
	}
	return r
}

func least(p int64) int64 {
	switch p % 13 {
	case 1, 3, 4, 9, 10, 12:
	default:
		return 0
	}
	r := root13(p)
	x := (3 + r) * ((p + 1) / 2) % p
	delta := -((x*x - 3*x - 1) / p) * power(r, p-2, p) % p
	x += p * ((delta + p) % p)
	other := (3 - x + p*p) % (p * p)
	if x < other {
		return x
	}
	return other
}

func main() {
	const limit = 10000000
	composite := make([]bool, limit+1)
	for p := 2; p*p <= limit; p++ {
		if !composite[p] {
			for i := p * p; i <= limit; i += p {
				composite[i] = true
			}
		}
	}
	var sum int64
	for p := 3; p <= limit; p += 2 {
		if !composite[p] {
			sum += least(int64(p))
		}
	}
	fmt.Println(sum)
}
