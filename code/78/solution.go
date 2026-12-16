package main

import "fmt"

func main() {
	const mod = 1_000_000
	partitions := []int64{1} // p(0) = 1
	for n := 1; ; n++ {
		var total int64
		for k := 1; ; k++ {
			first := k * (3*k - 1) / 2
			if first > n {
				break
			}
			// The two offsets for k have the same sign.
			pair := partitions[n-first]
			if first+k <= n {
				pair += partitions[n-first-k]
			}
			if k%2 == 1 {
				total += pair
			} else {
				total -= pair
			}
		}
		residue := total % mod
		if residue == 0 {
			fmt.Println(n)
			return
		}
		if residue < 0 {
			residue += mod
		}
		partitions = append(partitions, residue)
	}
}
