package main

import "fmt"

func bouncyEnd(n int) int {
	place := 1
	for place <= n/10 {
		place *= 10
	}
	prev := n / place
	up, down := false, false
	for place /= 10; place > 0; place /= 10 {
		digit := n / place % 10
		up = up || digit > prev
		down = down || digit < prev
		if up && down {
			return n - n%place + place - 1
		}
		prev = digit
	}
	return 0
}

func main() {
	n, nonBouncy := 1, 0
	for {
		end := bouncyEnd(n)
		if end == 0 {
			nonBouncy++
			n++
			continue
		}
		// The non-bouncy count stays constant throughout [n, end].
		target := 100 * nonBouncy
		if n <= target && target <= end {
			fmt.Println(target)
			return
		}
		n = end + 1
	}
}
