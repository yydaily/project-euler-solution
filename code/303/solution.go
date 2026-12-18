package main

import "fmt"

func main() {
	const limit = 10000
	// Reuse the queue and stamp each visited remainder with the current n.
	seen, queue := make([]int, limit), make([]int, limit+1)
	quotient := make([]int64, limit+1)
	var total int64
	for n := 1; n <= limit; n++ {
		tail := 1
	search:
		for head := 0; head < tail; head++ {
			first := 0
			if head == 0 {
				first = 1
			}
			for d := first; d <= 2; d++ {
				value := 10*queue[head] + d
				r := value % n
				q := 10*quotient[head] + int64(value/n)
				if r == 0 {
					total += q
					break search
				}
				if seen[r] != n {
					seen[r] = n
					queue[tail] = r
					quotient[tail] = q
					tail++
				}
			}
		}
	}
	fmt.Println(total)
}
