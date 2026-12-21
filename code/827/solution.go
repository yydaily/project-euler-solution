package main

import (
	"fmt"
	"math"
)

const mod int64 = 409120391

func divisors(n int64) []int64 {
	out := []int64{1}
	for n%2 == 0 {
		n /= 2
	}
	for p := int64(3); n > 1; p += 2 {
		if p*p > n {
			p = n
		}
		size, power := len(out), int64(1)
		for n%p == 0 {
			n /= p
			power *= p
			for _, d := range out[:size] {
				out = append(out, d*power)
			}
		}
	}
	return out
}

func partitions(n, bound int64, div, path []int64, out *[][]int64) {
	if n == 1 {
		*out = append(*out, append([]int64(nil), path...))
		return
	}
	for _, d := range div {
		if d > 1 && d <= bound && n%d == 0 {
			partitions(n/d, d, div, append(path, d/2), out)
		}
	}
}

func minimum(target int64) int64 {
	var one, three []int
	for p := 3; p < 500; p += 2 {
		prime := true
		for d := 3; d*d <= p; d += 2 {
			if p%d == 0 {
				prime = false
			}
		}
		if prime {
			if p%4 == 1 {
				one = append(one, p)
			} else {
				three = append(three, p)
			}
		}
	}
	var best []int64
	s := target + 1
	div := divisors(s)
	for _, a := range div {
		b := 2*(s/a) - 1
		var left, right [][]int64
		partitions(a, a, div, nil, &left)
		partitions(b, b, divisors(b), nil, &right)
		for _, l := range left {
			for _, r := range right {
				for even := 0; even <= 1 && even <= len(r); even++ {
					e := make([]int64, 500)
					if even == 1 {
						e[2] = r[0] + 1
					}
					for i, v := range l {
						e[one[i]] = v
					}
					for i, v := range r[even:] {
						e[three[i]] = v
					}
					delta := 0.0
					for p, v := range best {
						if e[p] != v {
							delta += float64(e[p]-v) * math.Log(float64(p))
						}
					}
					if best == nil || delta < 0 {
						best = e
					}
				}
			}
		}
	}
	value := int64(1)
	for p, e := range best {
		base := int64(p)
		for ; e > 0; e /= 2 {
			if e%2 == 1 {
				value = value * base % mod
			}
			base = base * base % mod
		}
	}
	return value
}

func solve() int64 {
	total, target := int64(0), int64(1)
	for k := 1; k <= 18; k++ {
		target *= 10
		total += minimum(target)
	}
	return total % mod
}

func main() {
	fmt.Println(solve())
}
