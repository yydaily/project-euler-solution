package main

import (
	"fmt"
	"math"
	"strings"
)

const turns = 50

type scores [2*turns + 1]float64

func expected() float64 {
	// Larry's order, labelled by Robin's FIFO positions. '0' means Larry only.
	dp := map[string]*scores{"": {turns: 1}}
	for turn := 0; turn < turns; turn++ {
		next := make(map[string]*scores)
		for state, dist := range dp {
			size := len(state)
			add := func(key string, delta, count int) {
				if next[key] == nil {
					next[key] = new(scores)
				}
				dest := next[key]
				for j := turns - turn; j <= turns+turn; j++ {
					dest[j+delta] += dist[j] * float64(count) / 10
				}
			}
			for label := byte('1'); label <= byte('0'+size); label++ {
				i := strings.IndexByte(state, label)
				delta := 0
				if i < 0 {
					i = 0
					delta = -1
				}
				add(state[:i]+state[i+1:]+string(label), delta, 1)
			}
			// Robin misses. A full queue loses its oldest label.
			labels := []byte(state)
			if size == 5 {
				for i, c := range labels {
					if c > '0' {
						labels[i]--
					}
				}
			}
			shifted := string(labels)
			unseen := 10 - size
			for i := 0; i < size; i++ {
				if state[i] == '0' {
					add(shifted[:i]+shifted[i+1:]+"5", 1, 1)
					unseen--
				}
			}
			if size == 5 {
				shifted = shifted[1:]
			}
			if unseen > 0 {
				add(shifted+string(byte('1'+len(shifted))), 0, unseen)
			}
		}
		dp = next
	}
	result := 0.0
	for _, dist := range dp {
		for j, p := range dist {
			result += math.Abs(float64(j-turns)) * p
		}
	}
	return result
}

func main() { fmt.Printf("%.8f\n", expected()) }
