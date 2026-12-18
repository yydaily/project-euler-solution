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
	boxes := make([]box, 0, count)
	for i := 1; i <= 6*count; i += 6 {
		x, y, z := s[i]%10000, s[i+1]%10000, s[i+2]%10000
		boxes = append(boxes, box{x, y, z, x + 1 + s[i+3]%399,
			y + 1 + s[i+4]%399, z + 1 + s[i+5]%399})
	}
	sort.Slice(boxes, func(i, j int) bool { return boxes[i].x < boxes[j].x })
	fmt.Println(volume(boxes))
}
