package main

import (
	"fmt"
	"sort"
)

const mod int64 = 999999893

type event struct{ period, count int64 }

func gcd(x, y int64) int64 {
	for y != 0 {
		x, y = y, x%y
	}
	if x < 0 {
		return -x
	}
	return x
}

func fixed(d int, q int64) int64 {
	var x, y int64 = 0, 1
	bit := 1
	for 2*bit <= d {
		bit *= 2
	}
	for ; bit > 0; bit /= 2 {
		a, b := x*(2*y-x+q)%q, (x*x+y*y)%q
		if d&bit != 0 {
			x, y = b, (a+b)%q
		} else {
			x, y = a, b
		}
	}
	g := gcd(x, y-1)
	if g == 0 {
		return q * q
	}
	det := (y-x-1)*(y-1) - x*x
	return gcd(g, q) * gcd(det/g, q)
}

func prepare(q, p int) []event {
	base := 2 * (p + 1)
	if p == 2 {
		base = 3
	} else if p == 5 {
		base = 20
	} else if p%5 == 1 || p%5 == 4 {
		base = p - 1
	}
	bound := base * (q / p)
	var ds []int
	for i := 1; i <= bound/i; i++ {
		if bound%i != 0 {
			continue
		}
		ds = append(ds, i)
		if i*i != bound {
			ds = append(ds, bound/i)
		}
	}
	sort.Ints(ds)
	var events []event
	for _, d := range ds {
		count := fixed(d, int64(q))
		for _, e := range events {
			if int64(d)%e.period == 0 {
				count -= e.count
			}
		}
		if count != 0 {
			events = append(events, event{int64(d), count})
		}
	}
	return events
}

func solve(n int) int64 {
	power := make([]int, n+1)
	events := make([][]event, n+1)
	for p := 2; p <= n; p++ {
		if power[p] != 0 {
			continue
		}
		for q := p; ; q *= p {
			for i := q; i <= n; i += q {
				power[i] = q
			}
			events[q] = prepare(q, p)
			if q > n/p {
				break
			}
		}
	}
	var combine func(int, int64) int64
	combine = func(m int, period int64) int64 {
		if m == 1 {
			return period * period % mod
		}
		q := power[m]
		var total int64
		for _, e := range events[q] {
			next := period / gcd(period, e.period) * e.period
			total = (total + e.count%mod*combine(m/q, next)) % mod
		}
		return total
	}
	var total int64
	for m := 1; m <= n; m++ {
		total += combine(m, 1)
	}
	return total % mod
}

func main() {
	fmt.Println(solve(1000000))
}
