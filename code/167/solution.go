package main

import "fmt"

func term(v, index int64) int64 {
	// Before 2v+2 the odd terms are v, v+2, ..., 2v+1.
	ones := (v + 3) / 2
	if index == 1 {
		return 2
	}
	if index <= ones+1 {
		return v + 2*(index-2)
	}
	if index == ones+2 {
		return 2*v + 2
	}

	// The only even terms are 2 and 2v+2 (Schmerl and Spiegel).
	mask := int64(1)<<(v+1) - 1
	initial := int64(1)<<ones - 1
	state := initial
	advance := func() int64 {
		bit := (state ^ (state >> v)) & 1
		state = ((state << 1) & mask) | bit
		return bit
	}
	var steps, hits int64
	for {
		hits += advance()
		steps++
		if state == initial {
			break
		}
	}

	offset := index - ones - 3
	value := 2*v + 1 + 2*steps*(offset/hits)
	offset %= hits
	for offset >= 0 {
		value += 2
		offset -= advance()
	}
	return value
}

func main() {
	var total int64
	for v := int64(5); v <= 21; v += 2 {
		total += term(v, 100000000000)
	}
	fmt.Println(total)
}
