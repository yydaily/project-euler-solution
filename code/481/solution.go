package main

import "fmt"

const n = 14

type row [n + 1]float64

func main() {
	f := [n + 1]int{1, 1}
	var p [n]float64
	for i := 2; i <= n; i++ {
		f[i] = f[i-1] + f[i-2]
	}
	for i := range p {
		p[i] = float64(f[i]) / float64(f[n])
	}
	// Last column stores expected duration, other columns store win probabilities.
	dp := make([][n]row, 1<<n)
	for mask := 1; mask < len(dp); mask++ {
		var a []int
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				a = append(a, i)
			}
		}
		m := len(a)
		rows := &dp[mask]
		if m == 1 {
			rows[a[0]][a[0]] = 1
			continue
		}
		miss := 1.0
		var first row
		for j, i := range a {
			var best *row
			for d := 1; d < m; d++ {
				out := a[(j+d)%m]
				next := j + 1
				if d == 1 {
					next++
				}
				v := &dp[mask^(1<<out)][a[next%m]]
				if best == nil || v[i] > best[i] {
					best = v
				}
			}
			rows[i][n] = 1
			for k, x := range best {
				rows[i][k] += p[i] * x
				first[k] += miss * rows[i][k]
			}
			miss *= 1 - p[i]
		}
		// A full cycle of failures returns to the first player.
		for k, x := range first {
			rows[a[0]][k] = x / (1 - miss)
		}
		for j := m - 1; j > 0; j-- {
			i, next := a[j], a[(j+1)%m]
			for k, x := range rows[next] {
				rows[i][k] += (1 - p[i]) * x
			}
		}
	}
	fmt.Printf("%.8f\n", dp[len(dp)-1][0][n])
}
