package main

import (
	"fmt"
)

const MOD int64 = 1000000007

func tri(n int64) int64 {
	x := n % MOD
	return x * (x + 1) / 2 % MOD
}

func squares(n int64) int64 {
	return tri(n) * (2*(n%MOD) + 1) % MOD * 333333336 % MOD
}

// Three adjacent entries hold the weighted totient sums of degrees 0, 1, 2.
func solve(m, n int64) int64 {
	b := 15000000
	mid := b + int(m/int64(b+1))
	size := 3 * (mid + int(n/int64(b+1)) + 1)
	f := make([]int64, size)
	for i := 1; i <= b; i++ {
		f[3*i] = int64(i)
	}
	for p := 2; p <= b; p++ {
		if f[3*p] == int64(p) {
			for j := 3 * p; j <= 3*b; j += 3 * p {
				f[j] -= f[j] / int64(p)
			}
		}
	}
	for i := 1; i <= b; i++ {
		term := f[3*i]
		for j := 3 * i; j < 3*i+3; j++ {
			f[j] = ((f[j-3] + term) % MOD)
			term = term * int64(i) % MOD
		}
	}
	for side := 0; side < 2; side++ {
		base, offset := m, b
		if side == 1 {
			base, offset = n, mid
		}
		for i := int(base / int64(b+1)); i > 0; i-- {
			t := base / int64(i)
			a, c := tri(t), squares(t)
			e := a * a % MOD
			var prev1, prev2 int64 = 1, 1
			for l := int64(2); l <= t; {
				q := t / l
				r := t / q
				j := 3 * int(q)
				if q > int64(b) {
					j = 3 * (offset + i*int(l))
				}
				s1, s2 := tri(r), squares(r)
				a = (a - (r-l+1)%MOD*f[j]) % MOD
				c = (c - (s1-prev1)*f[j+1]) % MOD
				e = (e - (s2-prev2)*f[j+2]) % MOD
				l = r + 1
				prev1 = s1
				prev2 = s2
			}
			pos := 3 * (offset + i)
			f[pos] = ((a + MOD) % MOD)
			f[pos+1] = ((c + MOD) % MOD)
			f[pos+2] = ((e + MOD) % MOD)
		}
	}

	x := m%MOD*tri(m-1)%MOD - squares(m-1)
	y := n%MOD*tri(n-1)%MOD - squares(n-1)
	ans := (x*y + x*tri(n-1) + y*tri(m-1)) % MOD
	prev := 0
	for l := int64(1); l <= m && l <= n; {
		u, v := m/l, n/l
		r := min(m/u, n/v)
		j := 3 * int(r)
		if r > int64(b) {
			j = 3 * (mid + int(v))
			if r == m/u {
				j = 3 * (b + int(u))
			}
		}
		a, c := m%MOD*(u%MOD)%MOD, n%MOD*(v%MOD)%MOD
		d, e := tri(u), tri(v)
		ans -= a * c % MOD * (f[j] - f[prev])
		ans += (a*e + c*d) % MOD * (f[j+1] - f[prev+1])
		ans -= d * e % MOD * (f[j+2] - f[prev+2])
		ans %= MOD
		l = r + 1
		prev = j
	}
	return (ans + MOD) % MOD
}

func main() {
	fmt.Println(solve(123400000000, 234500000000))
}
