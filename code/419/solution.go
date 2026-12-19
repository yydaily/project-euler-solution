package main

import (
	"fmt"
	"strconv"
	"strings"
)

const mask = (1 << 30) - 1

func say(s string) string {
	var out strings.Builder
	for i := 0; i < len(s); {
		j := i + 1
		for j < len(s) && s[j] == s[i] {
			j++
		}
		out.WriteString(strconv.Itoa(j - i))
		out.WriteByte(s[i])
		i = j
	}
	return out.String()
}

func candidate(last byte, right string) bool {
	for i := 0; i < 15; i++ {
		if last == right[0] {
			return false
		}
		right = say(right)
	}
	return true
}

type matrix [][]uint32

func multiply(a, b matrix) matrix {
	out := make(matrix, len(a))
	for i := range a {
		out[i] = make([]uint32, len(b))
		for k, factor := range a[i] {
			for j, v := range b[k] {
				out[i][j] = (out[i][j] + factor*v) & mask
			}
		}
	}
	return out
}

func main() {
	parts := []string{"1"}
	ids := map[string]int{"1": 0}
	var moves [][]int
	for i := 0; i < len(parts); i++ {
		s := say(parts[i])
		var row []int
		start := 0
		for j := 1; j <= len(s); j++ {
			if j < len(s) && !candidate(s[j-1], s[j:]) {
				continue
			}
			p := s[start:j]
			if _, ok := ids[p]; !ok {
				ids[p] = len(parts)
				parts = append(parts, p)
			}
			row = append(row, ids[p])
			start = j
		}
		moves = append(moves, row)
	}
	n := len(parts)
	base := make(matrix, n)
	for i, seq := range moves {
		base[i] = make([]uint32, n)
		for _, j := range seq {
			base[i][j]++
		}
		for j := 1; j < len(seq); j++ {
			left, right := parts[seq[j-1]], seq[j]
			for k := 0; k < n; k++ {
				if left[len(left)-1] == parts[right][0] {
					panic("unstable cut")
				}
				right = moves[right][0]
			}
		}
	}
	row := matrix{make([]uint32, n)}
	row[0][0] = 1
	for e := int64(1_000_000_000_000 - 1); e > 0; e >>= 1 {
		if e&1 != 0 {
			row = multiply(row, base)
		}
		if e > 1 {
			base = multiply(base, base)
		}
	}
	var result [3]uint32
	for i, s := range parts {
		for _, digit := range s {
			result[digit-'1'] += row[0][i]
		}
	}
	fmt.Printf("%d,%d,%d\n", result[0]&mask, result[1]&mask, result[2]&mask)
}
