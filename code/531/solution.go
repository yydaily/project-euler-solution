package main

import "fmt"

func main() {
	const start, limit = 1000000, 1005000
	phi, rest := make([]int, limit-start), make([]int, limit-start)
	for i := range phi {
		phi[i], rest[i] = start+i, start+i
	}
	for p := 2; p*p < limit; p++ {
		for i := (p - start%p) % p; i < len(phi); i += p {
			if rest[i]%p != 0 {
				continue
			}
			phi[i] -= phi[i] / p
			for rest[i]%p == 0 {
				rest[i] /= p
			}
		}
	}
	// At most one prime above the square root can remain.
	for i, r := range rest {
		if r > 1 {
			phi[i] -= phi[i] / r
		}
	}
	var total int64 = 0
	for n := start; n < limit; n++ {
		for m := n + 1; m < limit; m++ {
			a := n
			b := m
			var x int64 = 1
			var y int64 = 0
			for b != 0 {
				q := a / b
				remainder := a % b
				a = b
				b = remainder
				var next int64 = x - int64(q)*y
				x = y
				y = next
			}
			difference := phi[m-start] - phi[n-start]
			if difference%a == 0 {
				var period int64 = int64(m / a)
				var k int64 = ((int64(difference/a)*x)%period + period) % period
				total += int64(phi[n-start]) + int64(n)*k
			}
		}
	}
	fmt.Println(total)
}
