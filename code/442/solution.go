package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	const length = 19
	rank := int64(1000000000000000001) // Include zero.
	var words []string
	states := []string{""}
	seen := map[string]bool{}
	for p := int64(11); ; p *= 11 {
		s := strconv.FormatInt(p, 10)
		words = append(words, s)
		for i := 1; i < len(s); i++ {
			if !seen[s[:i]] {
				states = append(states, s[:i])
				seen[s[:i]] = true
			}
		}
		if p > ((1<<63)-1)/11 {
			break
		}
	}
	next := make([][10]int, len(states))
	for i, prefix := range states {
		for d := 0; d < 10; d++ {
			s := prefix + strconv.Itoa(d)
			best := 0
			for k, t := range states {
				if len(t) > len(states[best]) && strings.HasSuffix(s, t) {
					best = k
				}
			}
			for _, word := range words {
				if strings.HasSuffix(s, word) {
					best = -1
				}
			}
			next[i][d] = best
		}
	}
	ways := make([][]int64, length+1)
	for l := 0; l <= length; l++ {
		ways[l] = make([]int64, len(states))
		for i := range states {
			if l == 0 {
				ways[l][i] = 1
				continue
			}
			for _, dest := range next[i] {
				if dest >= 0 {
					ways[l][i] += ways[l-1][dest]
					if ways[l][i] > rank {
						ways[l][i] = rank
					}
				}
			}
		}
	}
	state := 0
	var answer int64
	for left := length - 1; left >= 0; left-- {
		for d, dest := range next[state] {
			if dest < 0 {
				continue
			}
			if rank > ways[left][dest] {
				rank -= ways[left][dest]
			} else {
				answer = answer*10 + int64(d)
				state = dest
				break
			}
		}
	}
	fmt.Println(answer)
}
