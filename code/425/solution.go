package main

import "fmt"

func root(parent []int32, x int32) int32 {
	for parent[x] != x {
		parent[x] = parent[parent[x]]
		x = parent[x]
	}
	return x
}

func main() {
	const limit = 10000000
	// Index i represents the odd number 2*i + 1.
	const size = (limit + 1) / 2
	composite := make([]bool, size)
	for i := 3; i*i <= limit; i += 2 {
		if !composite[i/2] {
			for j := i * i / 2; j < size; j += i {
				composite[j] = true
			}
		}
	}
	parent := make([]int32, size)
	var total int64
	for p := int32(3); p <= limit; p += 2 {
		index := p / 2
		if composite[index] {
			continue
		}
		// The only neighbors of 2 are 3, 5 and 7. Use the index of 3 as their root.
		if p < 10 {
			parent[index] = 1
			continue
		}
		parent[index] = index
		leader := index
		for place := int32(1); place <= p; place *= 10 {
			base := p - p/place%10*place
			if place > 1 && p/place < 10 && base < place/10 {
				base += place
			}
			step := place / 2
			if place == 1 {
				step = 1
			}
			for q := base / 2; q < index; q += step {
				if parent[q] == 0 {
					continue
				}
				other := root(parent, q)
				if other < leader {
					parent[leader] = other
					leader = other
				} else {
					parent[other] = leader
				}
			}
		}
		if leader != 1 {
			total += int64(p)
		}
	}
	fmt.Println(total)
}
