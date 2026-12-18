package main

import "fmt"

const width = 32

var ids = make(map[int]int)
var pairs [][2]int

func rowID(mask int) int {
	if id, ok := ids[mask]; ok {
		return id
	}
	id := len(ids)
	ids[mask] = id
	return id
}

func extend(x, y, a, b int) {
	if x == y {
		if x == width {
			pairs = append(pairs, [2]int{rowID(a), rowID(b)})
		}
		return
	}
	// Only the other endpoint can cause a new crack.
	for length := 2; length <= 3; length++ {
		end := min(x, y) + length
		if end > width {
			continue
		}
		seam := 0
		if end < width {
			seam = 1 << end
		}
		if x < y {
			extend(end, y, a|seam, b)
		} else {
			extend(x, end, a, b|seam)
		}
	}
}
func main() {
	// The first bricks must differ. Generate each unordered pair once.
	extend(2, 3, 1<<2, 1<<3)
	ways := make([]int64, len(ids))
	for i := range ways {
		ways[i] = 1
	}
	for height := 2; height <= 5; height++ {
		next := make([]int64, len(ids))
		for _, pair := range pairs {
			a, b := pair[0], pair[1]
			next[a] += ways[b]
			next[b] += ways[a]
		}
		ways = next
	}
	// Join two five-row walls across their middle seam in either order.
	var total int64
	for _, pair := range pairs {
		total += 2 * ways[pair[0]] * ways[pair[1]]
	}
	fmt.Println(total)
}
