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
	composite := make([]bool, limit+1)
	for i := 2; i*i <= limit; i++ {
		if !composite[i] {
			for j := i * i; j <= limit; j += i {
				composite[j] = true
			}
		}
	}
	parent := make([]int32, limit+1)
	var total int64
	for p := int32(2); p <= limit; p++ {
		if composite[p] {
			continue
		}
		parent[p] = p
		leader := p
		for place := int32(1); place <= p; place *= 10 {
			base := p - p/place%10*place
			if place > 1 && p/place < 10 && base < place/10 {
				base += place
			}
			for q := base; q < p; q += place {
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
		if leader != 2 {
			total += int64(p)
		}
	}
	fmt.Println(total)
}
