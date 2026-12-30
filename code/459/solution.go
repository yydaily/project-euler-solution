package main

import "fmt"

type axis struct {
	total int
	freq  []int64
}

func intervals(n int, triangular bool) axis {
	var lengths []int
	for k := 1; ; k++ {
		w := k * k
		if triangular {
			w = k * (k + 1) / 2
		}
		if w > n {
			break
		}
		lengths = append(lengths, w)
	}
	// A mex is at most len(lengths). XOR preserves this bit width.
	size := 1
	for size <= len(lengths) {
		size *= 2
	}
	prefix, seen := make([]int, n+1), make([]int, size)
	active := 0
	for i := 1; i <= n; i++ {
		if active < len(lengths) && lengths[active] == i {
			active++
		}
		prev := prefix[i-1]
		for _, w := range lengths[:active] {
			seen[prev^prefix[i-w]] = i
		}
		mex := 0
		for seen[mex] == i {
			mex++
		}
		prefix[i] = prev ^ mex
	}
	freq := make([]int64, size)
	for _, w := range lengths {
		for i := w; i <= n; i++ {
			freq[prefix[i]^prefix[i-w]]++
		}
	}
	for size > prefix[n]+1 && freq[size-1] == 0 {
		size--
	}
	return axis{prefix[n], freq[:size]}
}

func products(rows, cols int) [][]int {
	p := make([][]int, rows)
	for i := range p {
		p[i] = make([]int, cols)
	}
	for i := 1; i < rows; i++ {
		for j := 1; j < cols; j++ {
			switch {
			case i&(i-1) != 0:
				p[i][j] = p[i&-i][j] ^ p[i&(i-1)][j]
			case j&(j-1) != 0:
				p[i][j] = p[i][j&-j] ^ p[i][j&(j-1)]
			default:
				// Only pairs of basis bits require a mex.
				seen := make([]bool, i*j+1)
				for a := 0; a < i; a++ {
					for b := 0; b < j; b++ {
						v := p[a][j] ^ p[i][b] ^ p[a][b]
						if v <= i*j {
							seen[v] = true
						}
					}
				}
				for seen[p[i][j]] {
					p[i][j]++
				}
			}
		}
	}
	return p
}

func solve(n int) int64 {
	x, y := intervals(n, false), intervals(n, true)
	p := products(len(x.freq), len(y.freq))
	target := p[x.total][y.total]
	var answer int64
	for i, u := range x.freq {
		for j, v := range y.freq {
			if p[i][j] == target {
				answer += u * v
			}
		}
	}
	return answer
}

func main() { fmt.Println(solve(1000000)) }
