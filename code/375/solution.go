package main

import "fmt"

type group struct{ value, count int64 }

func solve(n int64) int64 {
	const mod = 50515093
	const first int64 = 290797 * 290797 % mod
	x, minimum := first, first
	period, pos := int64(1), int64(1)
	for period < n {
		x = x * x % mod
		if x == first {
			break
		}
		period++
		if x < minimum {
			minimum, pos = x, period
		}
	}

	// Subtract the global minimum. At a zero the suffix stack resets.
	answer, suffix := minimum*(n*(n+1)/2), int64(0)
	cycles, tail := (n-pos)/period, (n-pos)%period
	var sum int64
	x = first
	var stack []group
	for i := int64(1); i <= n && i <= pos+period; i++ {
		value, count := x-minimum, int64(1)
		for len(stack) > 0 && stack[len(stack)-1].value >= value {
			old := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			suffix -= old.value * old.count
			count += old.count
		}
		if value > 0 {
			stack = append(stack, group{value, count})
			suffix += value * count
		}
		sum += suffix
		if i == pos {
			answer += sum
			sum = 0
		}
		if i == pos+tail {
			answer += sum
		}
		x = x * x % mod
	}
	return answer + cycles*sum
}

func main() { fmt.Println(solve(2_000_000_000)) }
