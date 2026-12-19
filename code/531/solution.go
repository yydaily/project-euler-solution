package main

import "fmt"

func main() {
	limit := 1005000
	phi := make([]int, limit)
	for i := 0; i < limit; i++ {
		phi[i] = i
	}
	for p := 2; p < limit; p++ {
		if phi[p] == p {
			for j := p; j < limit; j += p {
				phi[j] -= phi[j] / p
			}
		}
	}
	var total int64 = 0
	for n := 1000000; n < limit; n++ {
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
			difference := phi[m] - phi[n]
			if difference%a == 0 {
				var period int64 = int64(m / a)
				var k int64 = ((int64(difference/a)*x)%period + period) % period
				total += int64(phi[n]) + int64(n)*k
			}
		}
	}
	fmt.Println(total)
}
