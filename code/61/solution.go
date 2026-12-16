package main

import "fmt"

type candidate struct {
	value, bit int
}

type search struct {
	byPrefix  [100][]candidate
	usedValue [10000]bool
}

func (s *search) extend(prefix, target, remaining, sum int) int {
	if remaining == 0 {
		if prefix == target {
			return sum
		}
		return 0
	}
	for _, c := range s.byPrefix[prefix] {
		// A value such as 8128 can belong to more than one type.
		if remaining&c.bit == 0 || s.usedValue[c.value] {
			continue
		}
		s.usedValue[c.value] = true
		result := s.extend(c.value%100, target, remaining^c.bit, sum+c.value)
		s.usedValue[c.value] = false
		if result != 0 {
			return result
		}
	}
	return 0
}

func main() {
	var s search
	var starts []int
	for sides := 3; sides <= 8; sides++ {
		for n := 1; ; n++ {
			value := n * ((sides-2)*n - (sides - 4)) / 2
			if value >= 10000 {
				break
			}
			if value < 1000 || value%100 < 10 {
				continue
			}
			if sides == 8 {
				starts = append(starts, value)
			} else {
				prefix := value / 100
				s.byPrefix[prefix] = append(s.byPrefix[prefix], candidate{value, 1 << (sides - 3)})
			}
		}
	}

	// Rotate the cycle to start with its octagonal number.
	const remaining = (1 << 5) - 1 // Types 3 through 7.
	for _, start := range starts {
		s.usedValue[start] = true
		result := s.extend(start%100, start/100, remaining, start)
		s.usedValue[start] = false
		if result != 0 {
			fmt.Println(result)
			return
		}
	}
	panic("no cycle found")
}
