package main

import "fmt"

const mod = 100000000

func triangle(t int64) int64 {
	if t < 0 {
		return 0
	}
	return ((t + 1) % (2 * mod)) * ((t + 2) % (2 * mod)) / 2 % mod
}
func rectangle(a, b, c, d, t int64) int64 {
	return triangle(t-a-c) - triangle(t-b-1-c) - triangle(t-a-d-1) + triangle(t-b-d-2)
}
func overlap(a, b, c, d int64) int64 { return max(0, min(b, d)-max(a, c)+1) }

func solve(n int64) int64 {
	if n == 1 {
		return 1
	}
	total := int64(3)
	// Each piece holds lower bound, upper bound, slope and intercept.
	pieces := [][4]int64{{0, 1, 0, 0}}
	for p := int64(1); 2*p < n; p *= 2 {
		pieces = append(pieces, [4]int64{2 * p, 3*p - 1, 0, p}, [4]int64{3 * p, 4*p - 1, 1, -2 * p})
		for _, q := range pieces {
			low, high := 2*p+q[0], min(n-1, 2*p+q[1])
			if q[0] >= 2*p || low > high {
				break
			}
			s := q[2]
			for _, x := range pieces {
				a, b := x[0], x[1]
				for _, y := range pieces {
					c, d := y[0], y[1]
					if a+c > high {
						break
					}
					if b+d < low {
						continue
					}
					// Match the optimum p + h(x+y-2p).
					delta := (p + q[3] - 2*p*s - x[3] - y[3]) * (1 - 2*s)
					if x[2] == s && y[2] == s {
						if delta == 0 {
							total += rectangle(a, b, c, d, high) - rectangle(a, b, c, d, low-1)
						}
					} else if x[2] == y[2] {
						if low <= delta && delta <= high {
							total += overlap(a, b, delta-d, delta-c)
						}
					} else if x[2] != s && a <= delta && delta <= b {
						total += overlap(c, d, low-delta, high-delta)
					} else if y[2] != s && c <= delta && delta <= d {
						total += overlap(a, b, low-delta, high-delta)
					}
				}
			}
		}
	}
	return (total%mod + mod) % mod
}
func main() { fmt.Printf("%08d\n", solve(1000000000000)) }
