package main

import (
	"fmt"
	"math"
	"sort"
)

func solve(n int) int {
	type troll struct{ h, reach, iq int }
	trolls := make([]troll, n)
	state := int64(1)
	next := func() int { v := int(state%101) + 50; state = state * 5 % 1000000007; return v }
	height := 0
	for i := range trolls {
		h := next()
		trolls[i] = troll{h, h + next(), next()}
		height += h
	}
	sort.Slice(trolls, func(i, j int) bool { return trolls[i].reach < trolls[j].reach })
	slack := height - int(math.Sqrt(float64(height)*float64(height)/2)) - 1
	dp := make([]int, slack+301)
	best := 0
	for _, a := range trolls {
		for t := slack + a.reach; t >= a.h; t-- {
			dp[t] = max(dp[t], dp[t-a.h]+a.iq)
			best = max(best, dp[t])
		}
	}
	return best
}
func main() { fmt.Println(solve(1000)) }
