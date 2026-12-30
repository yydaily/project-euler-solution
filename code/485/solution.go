package main

import (
	"fmt"
	"math"
)

func solve(u, k int) int64 {
	const block = 1 << 16
	limit := int(math.Sqrt(float64(u)))
	composite := make([]bool, limit+1)
	for p := 2; p*p <= limit; p++ {
		if !composite[p] {
			for j := p * p; j <= limit; j += p {
				composite[j] = true
			}
		}
	}
	rem, count := make([]int, block), make([]int, block)
	capacity := min(k, 2*limit)
	index, value := make([]int, capacity), make([]int, capacity)
	head, size, baseline := 0, 0, 0
	var total int64
	for lo := 1; lo <= u; lo += block {
		length := min(block, u-lo+1)
		for i := 0; i < length; i++ {
			rem[i], count[i] = lo+i, 1
		}
		for p := 2; p*p < lo+length; p++ {
			if composite[p] {
				continue
			}
			for i := (p - lo%p) % p; i < length; i += p {
				e := 1
				for rem[i]%p == 0 {
					rem[i] /= p
					e++
				}
				count[i] *= e
			}
		}
		// Keep the deque across blocks, discarding older dominated entries.
		for i := 0; i < length; i++ {
			v := count[i]
			if rem[i] > 1 {
				v *= 2
			}
			// Every window contains a multiple of each number from 1 to k.
			if lo+i <= k {
				baseline = max(baseline, v)
			}
			if size > 0 && index[head] <= lo+i-k {
				head = (head + 1) % capacity
				size--
			}
			if v > baseline {
				for size > 0 && value[(head+size-1)%capacity] <= v {
					size--
				}
				tail := (head + size) % capacity
				index[tail], value[tail] = lo+i, v
				size++
			}
			if lo+i >= k {
				if size > 0 {
					total += int64(value[head])
				} else {
					total += int64(baseline)
				}
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(100000000, 100000)) }
