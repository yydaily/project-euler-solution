package main

import "fmt"

const limit int64 = 10000000000
const root = 99999

var factor [root + 1]int
var primes []int

func take(value int64, p, exponent int, pending map[int]int) int64 {
	budget := (limit - 1) / value
	base, power := int64(p), int64(1)
	for i := 0; i < exponent; i++ {
		power *= base
	}
	if power > budget {
		return 0
	}
	need := make(map[int]int, len(pending))
	for q, e := range pending {
		if q != p {
			need[q] = e
		}
	}
	for t := p - 1; t > 1; t /= factor[t] {
		q := factor[t]
		need[q]++
		if need[q] == 3 {
			delete(need, q)
		}
	}
	var total int64
	step := base * base * base
	for {
		total += search(value*power, p, need)
		if power > budget/step {
			break
		}
		power *= step
	}
	return total
}
func search(value int64, ceiling int, pending map[int]int) int64 {
	forced := 1
	for p := range pending {
		if p > forced {
			forced = p
		}
	}
	var total int64
	if forced == 1 && value > 1 {
		total = value
	}
	if forced > 1 {
		exponent := 1
		if pending[forced] == 1 {
			exponent = 3
		}
		total += take(value, forced, exponent, pending)
	}
	// A larger optional prime must occur at least twice.
	for _, p := range primes {
		if p >= ceiling || int64(p)*int64(p) > (limit-1)/value {
			break
		}
		if p > forced {
			total += take(value, p, 2, pending)
		}
	}
	return total
}
func main() {
	for p := 2; p <= root; p++ {
		if factor[p] != 0 {
			continue
		}
		primes = append(primes, p)
		for j := p; j <= root; j += p {
			factor[j] = p
		}
	}
	fmt.Println(search(1, root+1, nil))
}
