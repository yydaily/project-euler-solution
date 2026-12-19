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
	index, value := make([]int, k), make([]int, k)
	head, size := 0, 0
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
			if size > 0 && index[head] <= lo+i-k {
				head = (head + 1) % k
				size--
			}
			for size > 0 && value[(head+size-1)%k] <= v {
				size--
			}
			tail := (head + size) % k
			index[tail], value[tail] = lo+i, v
			size++
			if lo+i >= k {
				total += int64(value[head])
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(100000000, 100000)) }
