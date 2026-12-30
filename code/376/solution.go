package main

import "fmt"

type state struct{ a, b, c, u, v, w int }

func remaining(need, won int) int {
	if won >= need {
		return 0
	}
	return need - won
}

func solve(n int) int64 {
	// Faces already assigned, then wins still needed for A>B, B>C, C>A.
	dp := map[state]int64{{0, 0, 0, 19, 19, 19}: 1}
	var total, choose int64 = 0, 1
	for used := 1; used <= n && used <= 18; used++ {
		next := make(map[state]int64)
		for p, ways := range dp {
			for i := p.a; i <= 6; i++ {
				r := remaining(p.u, (i-p.a)*p.b)
				if r > 6*(6-i) {
					break
				}
				for j := p.b; j <= 6; j++ {
					s := remaining(p.v, (j-p.b)*p.c)
					if s > 6*(6-j) {
						break
					}
					for k := p.c; k <= 6; k++ {
						if i == p.a && j == p.b && k == p.c {
							continue
						}
						t := remaining(p.w, (k-p.c)*p.a)
						if t > 6*(6-k) {
							break
						}
						// Rotate to the least (face count, deficit), breaking ties cyclically.
						x, y, z := 20*i+r, 20*j+s, 20*k+t
						switch {
						case x <= y && x < z:
							next[state{i, j, k, r, s, t}] += ways
						case y <= z && y < x:
							next[state{j, k, i, s, t, r}] += ways
						default:
							next[state{k, i, j, t, r, s}] += ways
						}
					}
				}
			}
		}
		dp = next
		choose = choose * int64(n-used+1) / int64(used)
		total += choose * dp[state{6, 6, 6, 0, 0, 0}]
	}
	return total / 3 // Three rotations of each directed cycle.
}

func main() { fmt.Println(solve(30)) }
