package main

import (
	"fmt"
)

const capWays = 10000000000000000

var memo [34][32][105]int64

func countWays(left, mask, rem int) int64 {
	if left == 0 {
		if mask == 31 && rem == 0 {
			return 1
		}
		return 0
	}
	if v := memo[left][mask][rem]; v > 0 {
		return v - 1
	}
	var sum int64
	for i := 0; i < 5; i++ {
		sum += countWays(left-1, mask^(1<<i), (rem*10+2*i+1)%105)
		if sum >= capWays {
			sum = capWays
			break
		}
	}
	memo[left][mask][rem] = sum + 1
	return sum
}

func solve(rank int64) string {
	length := 5
	for rank > countWays(length, 0, 0) {
		rank -= countWays(length, 0, 0)
		length += 2
	}
	var answer []byte
	mask, rem := 0, 0
	for left := length - 1; left >= 0; left-- {
		for i := 0; i < 5; i++ {
			next := (rem*10 + 2*i + 1) % 105
			size := countWays(left, mask^(1<<i), next)
			if rank > size {
				rank -= size
			} else {
				answer = append(answer, byte('1'+2*i))
				mask ^= 1 << i
				rem = next
				break
			}
		}
	}
	return string(answer)
}

func main() {
	fmt.Println(solve(10000000000000000))
}
