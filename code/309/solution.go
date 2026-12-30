package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func ladders(limit int, offsets, heights []int32) {
	for m := 2; m*m < limit; m++ {
		for n := 1 + m%2; n < m; n += 2 {
			c := m*m + n*n
			if c >= limit {
				break
			}
			if gcd(m, n) != 1 {
				continue
			}
			a, b := m*m-n*n, 2*m*n
			for k := 1; k*c < limit; k++ {
				x, y := k*a, k*b
				if heights == nil {
					offsets[x]++
					offsets[y]++
				} else {
					offsets[x]--
					offsets[y]--
					heights[offsets[x]] = int32(y)
					heights[offsets[y]] = int32(x)
				}
			}
		}
	}
}

func count(limit int) int64 {
	// Count both orientations and reserve one contiguous range per width.
	offsets := make([]int32, limit+1)
	ladders(limit, offsets, nil)
	for w := 1; w <= limit; w++ {
		offsets[w] += offsets[w-1]
	}
	heights := make([]int32, offsets[limit])
	ladders(limit, offsets, heights)

	// The descending cursors now mark the beginnings of the groups.
	var result int64
	for w := 1; w < limit; w++ {
		group := heights[offsets[w]:offsets[w+1]]
		for i, a := range group {
			for _, b := range group[:i] {
				if int64(a)*int64(b)%int64(a+b) == 0 {
					result++
				}
			}
		}
	}
	return result
}

func main() { fmt.Println(count(1000000)) }
