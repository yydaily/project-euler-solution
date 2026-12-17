package main

import (
	"bufio"
	"fmt"
	"math/bits"
	"os"
	"strings"
)

type sudoku struct {
	grid              [81]int
	rows, cols, boxes [9]int
}

func (s *sudoku) set(pos, digit int) {
	r, c := pos/9, pos%9
	// Exactly one of the old and new digits is zero.
	bit := 1 << (s.grid[pos] | digit)
	s.rows[r] ^= bit
	s.cols[c] ^= bit
	s.boxes[r/3*3+c/3] ^= bit
	s.grid[pos] = digit
}

func (s *sudoku) solve() bool {
	best, choices, count := -1, 0, 10
	for pos := range s.grid {
		if s.grid[pos] != 0 {
			continue
		}
		r, c := pos/9, pos%9
		mask := 0x3fe &^ (s.rows[r] | s.cols[c] | s.boxes[r/3*3+c/3])
		if mask == 0 {
			return false
		}
		if size := bits.OnesCount(uint(mask)); size < count {
			best, choices, count = pos, mask, size
			if count == 1 {
				break
			}
		}
	}
	if best == -1 {
		return true
	}
	for ; choices != 0; choices &= choices - 1 {
		s.set(best, bits.TrailingZeros(uint(choices)))
		if s.solve() {
			return true
		}
		s.set(best, 0)
	}
	return false
}

func main() {
	file, err := os.Open("in")
	if err != nil {
		file, err = os.Open("code/96/in")
	}
	if err != nil {
		panic(err)
	}
	defer file.Close()
	var s sudoku
	total, pos := 0, 0
	lines := bufio.NewScanner(file)
	for lines.Scan() {
		line := lines.Text()
		if strings.HasPrefix(line, "Grid") {
			continue
		}
		for _, ch := range line {
			if ch != '0' {
				s.set(pos, int(ch-'0'))
			}
			pos++
		}
		if pos == 81 {
			if !s.solve() {
				panic("unsolvable grid")
			}
			total += 100*s.grid[0] + 10*s.grid[1] + s.grid[2]
			s, pos = sudoku{}, 0
		}
	}
	if err := lines.Err(); err != nil {
		panic(err)
	}
	fmt.Println(total)
}
