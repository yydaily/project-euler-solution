package main

import "fmt"

func coefficient(r, a int) int {
	u, v, s := 1, 0, a
	for s != 0 {
		q := r / s
		r, s = s, r-q*s
		u, v = v, u-q*v
	}
	if r != 1 {
		return 0
	}
	return (-2*u%a + a) % a
}

func main() {
	const limit = 20000000
	best := make([]int32, limit+1)
	for n := 3; n <= limit; n++ {
		best[n] = 1
		if n%8 == 0 {
			best[n] = int32(n/2 + 1)
		}
	}
	for a := 3; a*a <= limit; a++ {
		end := limit / a
		table := make([]int, a)
		for r := 1; r < a && r <= end-a; r++ {
			table[r] = coefficient(r, a)
		}
		for b := a + 1; b <= end; b++ {
			t := table[b%a]
			if t == 0 {
				continue
			}
			n, x := a*b, 1+b*t
			high := x
			if n-x > high {
				high = n - x
			}
			if n%8 == 0 && n+n/2-high > high {
				high = n + n/2 - high
			}
			if int32(high) > best[n] {
				best[n] = int32(high)
			}
		}
	}
	var sum int64
	for _, v := range best {
		sum += int64(v)
	}
	fmt.Println(sum)
}
