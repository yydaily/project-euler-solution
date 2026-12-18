package main

import "fmt"

func matches(square int64) bool {
	for digit := int64(9); digit >= 1; digit-- {
		if square%10 != digit {
			return false
		}
		square /= 100
	}
	return true
}

func main() {
	// After removing two trailing zeros, the square ends in 9.
	roots := []int64{3, 7}
	place := int64(10)
	for _, digit := range []int64{8, 7, 6} {
		var candidates []int64
		for _, suffix := range roots {
			for pair := int64(0); pair < 100; pair++ {
				root := pair*place + suffix
				if root*root/(10*place)%10 == digit {
					candidates = append(candidates, root)
				}
			}
		}
		roots = candidates
		place *= 100
	}
	// The reduced square lies between 10^16 and 1.93 * 10^16.
	for prefix := int64(10); prefix <= 13; prefix++ {
		for _, suffix := range roots {
			root := prefix*place + suffix
			if matches(root * root) {
				fmt.Println(10 * root)
				return
			}
		}
	}
}
