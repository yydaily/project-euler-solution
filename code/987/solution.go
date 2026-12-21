package main

import (
	"fmt"
)

var start [8]int
var load, marked [13]int
var freq [10]int
var fact = [...]uint64{1, 1, 2, 6, 24}

func colours(mask, suits int) uint64 {
	if mask == 0 {
		return 1
	}
	if suits == 0 {
		return 0
	}
	j := 0
	for 2<<j <= mask {
		j++
	}
	rest := mask ^ (1 << j)
	ways := colours(rest, suits-1)
	for i := 0; i < j; i++ {
		diff := start[j] - start[i]
		if rest&(1<<i) != 0 && diff >= 5 && diff <= 8 {
			ways += colours(rest^(1<<i), suits-1)
		}
	}
	return uint64(suits) * ways
}

func avoid(j, mask int) uint64 {
	if j == 8 {
		ways := colours(mask, 4)
		for r := 0; r < 13; r++ {
			ways *= fact[4-marked[r]] / fact[4-load[r]]
		}
		return ways
	}
	all := avoid(j+1, mask)
	for i := 0; i < 5; i++ {
		marked[(start[j]+i)%13]++
	}
	flush := avoid(j+1, mask|(1<<j))
	for i := 0; i < 5; i++ {
		marked[(start[j]+i)%13]--
	}
	return all - flush
}

func visit(j, low, divisor int) uint64 {
	if j == 8 {
		return avoid(0, 0) / uint64(divisor)
	}
	var total uint64
	for s := low; s < 10; s++ {
		start[j] = s
		valid := true
		for i := 0; i < 5; i++ {
			load[(s+i)%13]++
			if load[(s+i)%13] > 4 {
				valid = false
			}
		}
		freq[s]++
		if valid {
			total += visit(j+1, s, divisor*freq[s])
		}
		freq[s]--
		for i := 0; i < 5; i++ {
			load[(s+i)%13]--
		}
	}
	return total
}
func solve() uint64 { return visit(0, 0, 1) }

func main() {
	fmt.Println(solve())
}
