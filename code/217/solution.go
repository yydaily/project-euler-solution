package main

import "fmt"

const mod int64 = 14_348_907 // 3^15
type group struct{ count, sum int64 }

func main() {
	groups := []group{{1, 0}}
	answer, place := int64(45), int64(1)
	for width := 1; width <= 23; width++ {
		next := make([]group, len(groups)+9)
		for s, old := range groups {
			for digit := 0; digit <= 9; digit++ {
				g := &next[s+digit]
				g.count = (g.count + old.count) % mod
				g.sum = (g.sum + 10*old.sum + int64(digit)*old.count) % mod
			}
		}
		place = place * 10 % mod
		for s, g := range next {
			// Remove strings starting with zero only from the left half.
			lc, ls := g.count, g.sum
			if s < len(groups) {
				lc = (lc - groups[s].count + mod) % mod
				ls = (ls - groups[s].sum + mod) % mod
			}
			left := ls * g.count % mod * place % mod
			right := lc * g.sum % mod
			even := left + right
			odd := 100*left + 10*right + 45*(lc*g.count%mod)*place
			answer = (answer + even + odd) % mod
		}
		groups = next
	}
	fmt.Println(answer)
}
