package main

import (
	"fmt"
)

func sector(limit int64) int64 {
	x := int64(1)
	for x*x <= limit {
		x++
	}
	y, count := x-1, int64(0)
	for i := int64(1); i < x; i++ {
		for i*i+i*y+y*y > limit {
			y--
		}
		count += y + 1
	}
	return count
}

func solve(n int) int64 {
	factor := make([]int, n+1)
	for p := 2; p <= n; p++ {
		if factor[p] == 0 {
			for j := p; j <= n; j += p {
				factor[j] = p
			}
		}
	}
	w, v := make([]int64, n+1), make([]int64, n+1)
	for i := 1; i <= n; i++ {
		t, power := i, 1
		for t%3 == 0 {
			t /= 3
			power += 2
		}
		delta := 1
		if t%3 == 2 {
			delta = -1
		}
		tau := 1
		for t > 1 {
			p, e := factor[t], 1
			for t%p == 0 {
				t /= p
				e += 2
			}
			tau *= e
			if p%3 == 1 {
				delta *= e
			}
		}
		w[i] = int64(3*((tau+delta)/2) - 2)
		v[i] = int64(3*tau*power-2) - w[i]
	}
	var total int64
	for i := 1; i <= n; i++ {
		for j := 2 * i; j <= n; j += i {
			w[j] -= w[i]
			v[j] -= v[i]
		}
		limit := int64(n) * int64(n) / (int64(i) * int64(i))
		if w[i] != 0 {
			total += w[i] * sector(limit)
		}
		if v[i] != 0 {
			total += v[i] * sector(limit/3)
		}
	}
	return 2 * total
}

func main() {
	fmt.Println(solve(2000000))
}
