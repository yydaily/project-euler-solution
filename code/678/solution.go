package main

import (
	"fmt"
	"math"
	"slices"
)

const filter = 7 * 13 * 19 * 31 * 37

var spf [1000001]int

func cubes(t int64, c, f int, d int64) int64 {
	if c == 1 {
		if d*d*d <= t {
			return 0
		}
		delta := 4*(t/d) - d*d
		if delta%3 != 0 {
			return 0
		}
		delta /= 3
		r := int64(math.Sqrt(float64(delta)))
		if r*r == delta && (d-r)%2 == 0 {
			return 1
		}
		return 0
	}
	p, v := spf[c], 0
	for c%p == 0 {
		c /= p
		v++
	}
	var ans int64
	for j := 0; j <= v*f && d <= 1600000 && d*d*d < 4*t; j++ {
		ans += cubes(t, c, f, d)
		d *= int64(p)
	}
	return ans
}
func squares(c, f int) int64 {
	ways := int64(1)
	for c > 1 {
		p, v := spf[c], 0
		for c%p == 0 {
			c /= p
			v++
		}
		if p%4 == 3 && v*f%2 == 1 {
			return 0
		}
		if p%4 == 1 {
			ways *= int64(1 + v*f)
		}
	}
	return ways / 2
}
func solve(n int64) int64 {
	limit := 1
	for int64(limit+1)*int64(limit+1)*int64(limit+1) <= n {
		limit++
	}
	for i := 2; i <= limit; i++ {
		spf[i] = i
	}
	for p := 2; p*p <= limit; p++ {
		if spf[p] == p {
			for j := p * p; j <= limit; j += p {
				spf[j] = p
			}
		}
	}
	var targets []int64
	possible := make([]bool, filter)
	var ans int64
	for c := 2; c <= limit; c++ {
		x := int64(c)
		t := x * x * x
		for f := 3; t <= n; f++ {
			targets = append(targets, t)
			possible[t%filter] = true
			ans += squares(c, f)
			if f%3 != 0 {
				ans += cubes(t, c, f, 1)
			}
			if t > n/x {
				break
			}
			t *= x
		}
	}
	slices.Sort(targets)
	for e := 4; e < 60; e++ {
		powers := []int64{1}
		for b := int64(2); ; b++ {
			v := int64(1)
			for j := 0; j < e; j++ {
				if v > n/b {
					v = n + 1
					break
				}
				v *= b
			}
			if v >= n {
				break
			}
			for _, u := range powers {
				t := u + v
				if t > n {
					break
				}
				if !possible[t%filter] {
					continue
				}
				i, _ := slices.BinarySearch(targets, t)
				for i < len(targets) && targets[i] == t {
					ans++
					i++
				}
			}
			powers = append(powers, v)
		}
	}
	return ans
}
func main() { fmt.Println(solve(1000000000000000000)) }
