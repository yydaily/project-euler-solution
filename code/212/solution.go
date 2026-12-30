package main

import (
	"fmt"
	"sort"
)

type box struct{ x, y, z, x1, y1, z1 int }

func volume(boxes []box) int64 {
	var total int64
	var overlaps []box
	for i, a := range boxes {
		overlaps = overlaps[:0]
		// Count only the part not covered by any later box.
		for _, b := range boxes[i+1:] {
			if b.x >= a.x1 {
				break
			}
			if b.y >= a.y1 || b.y1 <= a.y || b.z >= a.z1 || b.z1 <= a.z {
				continue
			}
			// b.x >= a.x, so the intersections remain sorted by their left edge.
			overlaps = append(overlaps, box{b.x, max(a.y, b.y), max(a.z, b.z),
				min(a.x1, b.x1), min(a.y1, b.y1), min(a.z1, b.z1)})
		}
		total += int64((a.x1-a.x)*(a.y1-a.y)*(a.z1-a.z)) - volume(overlaps)
	}
	return total
}

func main() {
	const count = 50_000
	s := make([]int, 6*count+1)
	for k := 1; k <= 6*count; k++ {
		if k <= 55 {
			t := int64(k)
			s[k] = int((100003 - 200003*t + 300007*t*t*t) % 1_000_000)
		} else {
			s[k] = (s[k-24] + s[k-55]) % 1_000_000
		}
	}
	// Clip each box to disjoint 800-by-800 cells in the yz-plane.
	const width = 800
	const side = (10000 + 399 + width - 1) / width
	cells := make([][]box, side*side)
	for i := 1; i <= 6*count; i += 6 {
		x, y, z := s[i]%10000, s[i+1]%10000, s[i+2]%10000
		x1 := x + 1 + s[i+3]%399
		y1 := y + 1 + s[i+4]%399
		z1 := z + 1 + s[i+5]%399
		for j := y / width * width; j < y1; j += width {
			for k := z / width * width; k < z1; k += width {
				id := j/width*side + k/width
				cells[id] = append(cells[id], box{x, max(y, j), max(z, k),
					x1, min(y1, j+width), min(z1, k+width)})
			}
		}
	}
	var total int64
	for _, cell := range cells {
		sort.Slice(cell, func(i, j int) bool { return cell[i].x < cell[j].x })
		total += volume(cell)
	}
	fmt.Println(total)
}
