package main

import (
	"bufio"
	"fmt"
	"math/bits"
	"os"
	"regexp"
)

type run struct {
	a, b    int
	cells   []int
	options [][3]int
}

func (r *run) prepare() {
	for mask := 2; mask < 1024; mask += 2 {
		if bits.OnesCount(uint(mask)) != len(r.cells) {
			continue
		}
		sum := 0
		for d := 1; d <= 9; d++ {
			if mask&(1<<d) != 0 {
				sum += d
			}
		}
		h, l := sum/10, sum%10
		if (r.a == 10) == (h == 0) && (r.a == r.b) == (h == l) {
			r.options = append(r.options, [3]int{mask, 1 << h, 1 << l})
		}
	}
}

func unique(m []int, cells []int) bool {
	used := 0
	for _, i := range cells {
		if m[i] == 0 {
			return false
		}
		if m[i]&(m[i]-1) == 0 {
			if used&m[i] != 0 {
				return false
			}
			used |= m[i]
		}
	}
	for _, i := range cells {
		if m[i]&(m[i]-1) != 0 {
			m[i] &^= used
		}
	}
	return true
}

func search(m [60]int, runs []run) int64 {
	for {
		before := m
		if !unique(m[:], []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}) {
			return -1
		}
		for _, r := range runs {
			if !unique(m[:], r.cells) {
				return -1
			}
			high, low, digits := 0, 0, 0
			for _, opt := range r.options {
				if m[r.a]&opt[1] == 0 || m[r.b]&opt[2] == 0 {
					continue
				}
				ok := true
				for _, i := range r.cells {
					if m[i]&opt[0] == 0 {
						ok = false
						break
					}
				}
				if ok {
					high |= opt[1]
					low |= opt[2]
					digits |= opt[0]
				}
			}
			if digits == 0 {
				return -1
			}
			m[r.a] &= high
			m[r.b] &= low
			for _, i := range r.cells {
				m[i] &= digits
			}
		}
		if m == before {
			break
		}
	}
	best := -1
	for i, mask := range m {
		if bits.OnesCount(uint(mask)) != 1 && (best < 0 || bits.OnesCount(uint(mask)) < bits.OnesCount(uint(m[best]))) {
			best = i
		}
	}
	if best < 0 {
		var value int64
		for _, mask := range m[:10] {
			value = value*10 + int64(bits.TrailingZeros(uint(mask)))
		}
		return value
	}
	for x := m[best]; x != 0; x &= x - 1 {
		m[best] = x & -x
		if value := search(m, runs); value >= 0 {
			return value
		}
	}
	return -1
}

var cells = regexp.MustCompile(`\([^)]+\)|[A-Z]`)
var clues = regexp.MustCompile(`[hv][A-J]+`)

func solve(line string) int64 {
	width := int(line[0] - '0')
	grid := cells.FindAllString(line, -1)
	id := make([]int, len(grid))
	// A-J, a fixed zero for single-digit sums, and at most 49 cells.
	var m [60]int
	for i := range m {
		m[i] = 1
		if i < 10 {
			m[i] = 1023
		}
	}
	size := 11
	for i, cell := range grid {
		id[i] = -1
		c := cell[0]
		if c == 'O' {
			id[i] = size
			size++
		}
		if c >= 'A' && c <= 'J' {
			id[i] = int(c - 'A')
		}
		if id[i] >= 0 {
			m[id[i]] = 1022
		}
	}
	var runs []run
	for i, cell := range grid {
		for _, s := range clues.FindAllString(cell, -1) {
			r := run{a: 10, b: int(s[len(s)-1] - 'A')}
			if len(s) == 3 {
				r.a = int(s[1] - 'A')
			}
			step := 1
			if s[0] == 'v' {
				step = width
			}
			for j := i + step; j < len(id) && id[j] >= 0; j += step {
				r.cells = append(r.cells, id[j])
			}
			r.prepare()
			runs = append(runs, r)
		}
	}
	return search(m, runs)
}

func main() {
	file, err := os.Open("0424_kakuro200.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	input := bufio.NewScanner(file)
	var total int64
	for input.Scan() {
		value := solve(input.Text())
		if value < 0 {
			panic(input.Text())
		}
		total += value
	}
	if err := input.Err(); err != nil {
		panic(err)
	}
	fmt.Println(total)
}
