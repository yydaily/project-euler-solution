package main

import "fmt"

const modulus = 10000000000

type counts map[string]int64

// Balanced parentheses enumerate noncrossing matchings in cyclic order.
func matchings(degree int) [][]int {
	var result [][]int
	for mask := 0; mask < 1<<degree; mask++ {
		var stack, pairs []int
		for i := 0; i < degree; i++ {
			if mask>>i&1 == 1 {
				stack = append(stack, i)
			} else {
				if len(stack) == 0 {
					break
				}
				pairs = append(pairs, stack[len(stack)-1], i)
				stack = stack[:len(stack)-1]
			}
		}
		if len(pairs) == degree {
			result = append(result, pairs)
		}
	}
	return result
}

func advance(dp counts, pos, incoming, outgoing int) counts {
	size := 0
	for state := range dp {
		size = len(state)
		break
	}
	var local, keep []int
	for i := 0; i < incoming; i++ {
		local = append(local, pos+i)
	}
	for i := 0; i < outgoing; i++ {
		local = append(local, size+outgoing+i)
	}

	// Replace the incoming ends by new frontier ends in reverse cyclic order.
	for i := 0; i < pos; i++ {
		keep = append(keep, i)
	}
	for i := 0; i < outgoing; i++ {
		keep = append(keep, size+i)
	}
	for i := pos + incoming; i < size; i++ {
		keep = append(keep, i)
	}
	rank := make([]byte, size+outgoing)
	for i, v := range keep {
		rank[v] = byte(i)
	}

	next := counts{}
	options := matchings(incoming + outgoing)
	for state, ways := range dp {
		initial := []byte(state)
		for i := 2*outgoing - 1; i >= 0; i-- {
			initial = append(initial, byte(size+i))
		}
		for _, pairs := range options {
			mate := append([]byte(nil), initial...)
			valid := true
			for i := 0; i < len(pairs); i += 2 {
				a, b := local[pairs[i]], local[pairs[i+1]]
				x, y := mate[a], mate[b]
				if int(x) == b && (len(keep) > 0 || i+2 < len(pairs)) {
					valid = false // Premature cycle.
					break
				}
				mate[x], mate[y] = y, x
			}
			if valid {
				key := make([]byte, len(keep))
				for i, v := range keep {
					key[i] = rank[mate[v]]
				}
				next[string(key)] = (next[string(key)] + ways) % modulus
			}
		}
	}
	return next
}

func paths(width, height int) int64 {
	dp := counts{"": 1}
	for row := 0; row <= height; row++ {
		pos := 0
		for col := 0; col <= width; col++ {
			vertical, horizontal := 2, 2
			if col == 0 || col == width {
				vertical = 1
			}
			if row == 0 || row == height {
				horizontal = 1
			}
			incoming, down, right := 0, 0, 0
			if row > 0 {
				incoming += vertical
			}
			if col > 0 {
				incoming += horizontal
			}
			if row < height {
				down = vertical
			}
			if col < width {
				right = horizontal
			}
			dp = advance(dp, pos, incoming, down+right)
			pos += down
		}
	}
	return dp[""]
}

func main() { fmt.Println(paths(6, 10)) }
