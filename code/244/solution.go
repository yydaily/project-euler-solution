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
	distances := [2]map[string]int{{start: 0}, {target: 0}}
	layers := [2][]string{{start}, {target}}
	var meeting []string
	if start == target {
		meeting = append(meeting, start)
	}
	for len(meeting) == 0 {
		side := 0
		if len(layers[1]) < len(layers[0]) {
			side = 1
		}
		current, other := distances[side], distances[1-side]
		var following []string
		// Finish the whole layer so all shortest-path intersections survive.
		for _, board := range layers[side] {
			for _, next := range moves(board) {
				if _, ok := current[next.board]; ok {
					continue
				}
				current[next.board] = current[board] + 1
				following = append(following, next.board)
				if _, ok := other[next.board]; ok {
					meeting = append(meeting, next.board)
				}
			}
		}
		layers[side] = following
	}

	// Extend distances to the target along all shortest prefixes.
	forward, distance := distances[0], distances[1]
	for head := 0; head < len(meeting); head++ {
		board := meeting[head]
		for _, next := range moves(board) {
			depth, ok := forward[next.board]
			if _, seen := distance[next.board]; ok && depth == forward[board]-1 && !seen {
				distance[next.board] = distance[board] + 1
				meeting = append(meeting, next.board)
			}
		}
	}
	fmt.Println(visit(start, 0, distance))
}
