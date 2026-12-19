package main

import "fmt"

func power(e int, mod int64) int64 {
	x, v := int64(10), int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			v = v * x % mod
		}
		x = x * x % mod
	}
	return v
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func solve(limit int) int64 {
	size := (limit + 1) / 2
	factor := make([]uint16, size)
	order := make([]int32, size)
	for p := 3; p*p <= limit; p += 2 {
		if factor[p/2] != 0 {
			continue
		}
		for i := p * p / 2; i < size; i += p {
			factor[i] = uint16(p)
		}
	}
	for n := 3; n <= limit; n += 2 {
		if n%5 == 0 {
			continue
		}
		p := int(factor[n/2])
		if p == 0 {
			r := n - 1
			for m := r; m > 1; {
				q := 2
				if m%2 != 0 {
					q = int(factor[m/2])
					if q == 0 {
						q = m
					}
				}
				if power(r/q, int64(n)) == 1 {
					r /= q
				}
				m /= q
			}
			order[n/2] = int32(r)
		} else {
			m := n / p
			for m%p == 0 {
				m /= p
			}
			if m == 1 {
				r := int(order[n/p/2])
				if power(r, int64(n)) != 1 {
					r *= p
				}
				order[n/2] = int32(r)
			} else {
				a, b := int(order[m/2]), int(order[n/m/2])
				order[n/2] = int32(a / gcd(a, b) * b)
			}
		}
	}
	var sum int64
	for a := limit; a > 0; a /= 2 {
		for b := a; b > 0; b /= 5 {
			for _, v := range order[1 : (b+1)/2] {
				sum += int64(v)
			}
		}
	}
	return sum
}

func main() { fmt.Println(solve(100_000_000)) }
