package main

import "fmt"

func solve(n int) int64 {
	a, b := make([]int, n), make([]int, n)
	for limit := 16; ; limit *= 2 {
		composite := make([]bool, limit+1)
		p, c := 0, 0
		for i := 2; i <= limit; i++ {
			digit := (i-1)%9 + 1
			if !composite[i] {
				if p < n {
					a[p] = digit
					p++
				}
				for k := i + i; k <= limit; k += i {
					composite[k] = true
				}
			} else if c < n {
				b[c] = digit
				c++
			}
		}
		if p == n && c == n {
			break
		}
	}

	// LCS lengths use two rows. Keep only the chosen direction per cell.
	takeA := make([]bool, n*n)
	below, row := make([]int, n+1), make([]int, n+1)
	for i := n - 1; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {
			if a[i] == b[j] {
				row[j] = below[j+1] + 1
			} else {
				first := below[j] > row[j+1] || (below[j] == row[j+1] && a[i] < b[j])
				takeA[i*n+j] = first
				if first {
					row[j] = below[j]
				} else {
					row[j] = row[j+1]
				}
			}
		}
		below, row = row, below
	}

	var value int64
	i, j := 0, 0
	for i < n || j < n {
		var digit int
		if i < n && j < n && a[i] == b[j] {
			digit = a[i]
			i++
			j++
		} else if j == n || (i < n && takeA[i*n+j]) {
			digit = a[i]
			i++
		} else {
			digit = b[j]
			j++
		}
		value = (10*value + int64(digit)) % 1000000007
	}
	return value
}

func main() { fmt.Println(solve(10000)) }
