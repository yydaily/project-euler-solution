package main

import (
	"fmt"
	"math/big"
)

const p int64 = 2000000011
const limit = 256

type entry struct{ cost, a, b, c int }

func inverse(x int64) int64 {
	y := int64(1)
	for e := p - 2; e > 0; e /= 2 {
		if e%2 == 1 {
			y = y * x % p
		}
		x = x * x % p
	}
	return y
}
func solve() *big.Int {
	small := make(map[int64]entry)
	for a, x := 0, int64(1); a <= limit; a, x = a+1, x*2%p {
		for b, y := 0, x; a+2*b <= limit; b, y = b+1, y*3%p {
			for c, z := 0, y; a+2*b+4*c <= limit; c, z = c+1, z*5%p {
				cost := a + 2*b + 4*c
				if hit, ok := small[z]; !ok || cost < hit.cost {
					small[z] = entry{cost, a, b, c}
				}
			}
		}
	}
	var primes, path, answer []int
	var inv []int64
	for q := 7; q <= limit+1; q++ {
		d := 2
		for d*d <= q && q%d != 0 {
			d++
		}
		if d*d > q {
			primes = append(primes, q)
			inv = append(inv, inverse(int64(q)))
		}
	}
	best := limit + 1
	var search func(int, int, int64)
	search = func(start, cost int, need int64) {
		if h, ok := small[need]; ok && cost+h.cost < best {
			best = cost + h.cost
			answer = answer[:0]
			for i := 0; i < h.a; i++ {
				answer = append(answer, 2)
			}
			for i := 0; i < h.b; i++ {
				answer = append(answer, 3)
			}
			for i := 0; i < h.c; i++ {
				answer = append(answer, 5)
			}
			answer = append(answer, path...)
		}
		for i := start; i < len(primes) && cost+primes[i]-1 < best; i++ {
			path = append(path, primes[i])
			search(i, cost+primes[i]-1, need*inv[i]%p)
			path = path[:len(path)-1]
		}
	}
	search(0, 0, p-1)
	used := map[int64]bool{}
	value := int64(1)
	product := big.NewInt(1)
	for _, q := range answer {
		x := inverse(value)
		value = value * int64(q) % p
		if value == x || used[x] || used[value] {
			panic("Repeated endpoint")
		}
		used[x], used[value] = true, true
		product.Mul(product, big.NewInt(int64(q)))
	}
	if value != p-1 {
		panic("No certificate")
	}
	return product
}
func main() { fmt.Println(solve()) }
