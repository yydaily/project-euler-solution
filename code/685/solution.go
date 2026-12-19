package main

import (
	"fmt"
)

const mod int64 = 1000000007
const capRank int64 = 10000000000000000

func power(e int64) int64 {
	base, ans := int64(10), int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			ans = ans * base % mod
		}
		base = base * base % mod
	}
	return ans
}
func ways(length, h int64) int64 {
	if h > 9*length {
		return 0
	}
	h = min(h, 9*length-h)
	if h > 10 {
		var total int64
		for d := int64(0); d <= 9; d++ {
			total += ways(length-1, h-d)
			if total >= capRank {
				return capRank
			}
		}
		return total
	}
	count := int64(1)
	for i := int64(1); i <= h; i++ {
		if count > 2*capRank*i/(length+i-1) {
			return capRank
		}
		count = count * (length + i - 1) / i
	}
	if h == 10 {
		count -= length
	}
	return count
}
func firstTwo(length, p int64) int64 {
	b := 2*length + 1 - p
	if p > 2*capRank/b {
		return capRank
	}
	return p * b / 2
}
func selectNumber(target, rank int64) int64 {
	length := (target + 8) / 9
	h := 9*length - target
	for ways(length, h) < rank {
		length++
		h += 9
	}
	ans := power(length) - 1
	for h > 0 {
		if h == 1 {
			ans -= power(length - rank)
			break
		}
		if h == 2 {
			lo, hi := int64(0), length
			for lo+1 < hi {
				mid := (lo + hi) / 2
				if firstTwo(length, mid) < rank {
					lo = mid
				} else {
					hi = mid
				}
			}
			rank -= firstTwo(length, lo)
			length -= lo
		}
		length--
		for d := min(h, int64(9)); d > 0; d-- {
			count := ways(length, h-d)
			if rank <= count {
				ans -= d * power(length)
				h -= d
				break
			}
			rank -= count
		}
	}
	return (ans%mod + mod) % mod
}
func solve(n int64) int64 {
	var ans int64
	for i := int64(1); i <= n; i++ {
		ans += selectNumber(i*i*i, i*i*i*i)
	}
	return ans % mod
}
func main() { fmt.Println(solve(10000)) }
