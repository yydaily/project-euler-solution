package main

import "fmt"

func rotateRight(n, place int) int {
	return (n%10)*place + n/10
}

// Only the smallest member counts the distinct rotations in its group.
func groupSize(n, place int) int {
	size := 1
	for r := rotateRight(n, place); r != n; r = rotateRight(r, place) {
		if r < n {
			return 0
		}
		size++
	}
	return size
}

func isCircular(n, place int) bool {
	rotation := n
	for {
		// All rotations are odd and have at least two digits.
		for d := 3; d*d <= rotation; d += 2 {
			if rotation%d == 0 {
				return false
			}
		}
		rotation = rotateRight(rotation, place)
		if rotation == n {
			return true
		}
	}
}

func countExtensions(prefix, place int) int {
	if place == 1_000_000 {
		return 0
	}

	count := 0
	// Every digit eventually becomes the units digit.
	for _, digit := range [...]int{1, 3, 7, 9} {
		n := prefix*10 + digit
		size := groupSize(n, place)
		if place > 1 && size > 0 && isCircular(n, place) {
			count += size
		}
		count += countExtensions(n, place*10)
	}
	return count
}

func main() {
	// Count the one-digit primes 2, 3, 5 and 7 separately.
	fmt.Println(4 + countExtensions(0, 1))
}
