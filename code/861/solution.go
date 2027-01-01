package main

import (
	"fmt"
)

const n int64 = 1000000000000
const r = 1000000

var small, large [r + 1]int64
var primes []int64

func tables() {
	primes = primes[:0]
	for i := int64(1); i <= r; i++ {
		small[i] = i - 1
		large[i] = n/i - 1
	}
	for p := int64(2); p <= r; p++ {
		if small[p] == small[p-1] {
			continue
		}
		prev := small[p-1]
		primes = append(primes, p)
		end := min(r, n/(p*p))
		mid := min(end, r/p)
		for i := int64(1); i <= mid; i++ {
			large[i] -= large[i*p] - prev
		}
		q := n / p
		for i := mid + 1; i <= end; i++ {
			large[i] -= small[q/i] - prev
		}
		for v := int64(r); v >= p*p; v-- {
			small[v] -= small[v/p] - prev
		}
	}
}

func count(left int64, start, ways int) int64 {
	var total int64
	// Count all choices of a final prime of exponent one at once.
	if 4 <= ways*2 && ways*2 <= 20 {
		var pi int64
		if left <= r {
			pi = small[left]
		} else {
			pi = large[n/left]
		}
		total = max(0, pi-int64(start))
	}
	for i := start; i < len(primes); i++ {
		p := primes[i]
		if p*p > left {
			break
		}
		q := left / p
		// For p^3 > left only p^2 and p times one larger prime remain.
		if q < p*p {
			if 4 <= ways*2 && ways*2 <= 20 {
				total++
			}
			if 4 <= ways*4 && ways*4 <= 20 {
				var pi int64
				if q <= r {
					pi = small[q]
				} else {
					pi = large[n/q]
				}
				total += pi - int64(i) - 1
			}
			continue
		}
		for e := 1; q > 0; e, q = e+1, q/p {
			w := ways * (e + e%2)
			if w > 20 {
				break
			}
			if e > 1 && w >= 4 {
				total++
			}
			if w*2 <= 20 && q > p {
				total += count(q, i+1, w)
			}
		}
	}
	return total
}

func solve() int64 { tables(); return count(n, 0, 1) }

func main() {
	fmt.Println(solve())
}
