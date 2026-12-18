package main

import (
	"fmt"
	"strings"
)

const start = ".RBB" + "RRBB" + "RRBB" + "RRBB"
const target = ".BRB" + "BRBR" + "RBRB" + "BRBR"
const mod = 100_000_007

type move struct {
	board  string
	letter byte
}

func moves(board string) []move {
	blank := strings.IndexByte(board, '.')
	cells := []byte(board)
	result := make([]move, 0, 4)
	// The letter describes the tile, which moves opposite to the blank.
	for i, step := range []int{1, -1, 4, -4} {
		tile := blank + step
		if tile < 0 || tile >= 16 || (i < 2 && tile/4 != blank/4) {
			continue
		}
		cells[blank], cells[tile] = cells[tile], cells[blank]
		result = append(result, move{string(cells), "LRUD"[i]})
		cells[blank], cells[tile] = cells[tile], cells[blank]
	}
	return result
}

func visit(board string, checksum int64, distance map[string]int) int64 {
	if board == target {
		return checksum
	}
	var total int64
	for _, next := range moves(board) {
		if d, ok := distance[next.board]; ok && d == distance[board]-1 {
			total += visit(next.board, (243*checksum+int64(next.letter))%mod, distance)
		}
	}
	return total
}

func main() {
	distance := map[string]int{target: 0}
	queue := []string{target}
	for head := 0; distance[start] == 0; head++ {
		board := queue[head]
		for _, next := range moves(board) {
			if _, ok := distance[next.board]; !ok {
				distance[next.board] = distance[board] + 1
				queue = append(queue, next.board)
			}
		}
	}
	fmt.Println(visit(start, 0, distance))
}
