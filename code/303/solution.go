package main

import "fmt"

func main() {
	const limit = 10000
	// Reuse the queue and stamp each visited remainder with the current n.
	seen, queue := make([]int, limit), make([]int, limit)
	quotient, best := make([]int64, limit), make([]int64, limit+1)
	var total int64
	for n := 1; n <= limit; n++ {
		switch {
		case n <= 2:
			best[n] = 1
		case n%10 == 0:
			best[n] = best[n/10]
		case n%5 == 0:
			best[n] = 2 * best[n/5]
		case n%2 == 0 && best[n/2]%2 == 0:
			best[n] = best[n/2] / 2
		default:
			queue[0], queue[1] = 1, 2
			seen[1], seen[2] = n, n
			tail := 2
			for head := 0; head < tail; head++ {
				value := 10 * queue[head]
				r := value % n
				q := 10*quotient[head] + int64(value/n)
				// The three children share a quotient unless one is a multiple.
				if r == 0 || r+2 >= n {
					best[n] = q
					if r != 0 {
						best[n]++
					}
					break
				}
				for child := r; child <= r+2; child++ {
					if seen[child] == n {
						continue
					}
					seen[child] = n
					queue[tail] = child
					quotient[tail] = q
					tail++
				}
			}
		}
		total += best[n]
	}
	fmt.Println(total)
}
