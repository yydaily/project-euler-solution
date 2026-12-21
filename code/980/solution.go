package main

import (
	"fmt"
)

func solve(n int) int64 {
	var next [8][3]int
	for s := 0; s < 8; s++ {
		a := s & 3
		for b := 1; b <= 3; b++ {
			next[s][b-1] = s ^ b
			if a != 0 && (a == b || b == a%3+1) {
				next[s][b-1] ^= 4
			}
		}
	}
	var seed int64 = 88888888
	var freq [8]int64
	for i := 0; i < n; i++ {
		state := 0
		for j := 0; j < 50; j++ {
			state = next[state][seed%3]
			seed = 8888 * seed % 888888883
		}
		freq[state]++
	}
	var answer int64
	for s, v := range freq {
		inverse := s
		if s&3 != 0 {
			inverse ^= 4
		}
		answer += v * freq[inverse]
	}
	return answer
}

func main() {
	fmt.Println(solve(1000000))
}
