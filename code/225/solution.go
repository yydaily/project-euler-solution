package main

import "fmt"

func avoidsZero(n int) bool {
	a, b, c := 1, 1, 1
	for {
		a, b, c = b, c, (a+b+c)%n
		if c == 0 {
			return false
		}
		// Equal residues restart the same sequence scaled by a unit modulo n.
		if a == b && b == c {
			return true
		}
	}
}

func main() {
	var bases []int
	remaining := 124
	for n := 3; ; n += 2 {
		known := false
		for _, d := range bases {
			if n%d == 0 {
				known = true
				break
			}
		}
		if !known {
			if !avoidsZero(n) {
				continue
			}
			bases = append(bases, n)
		}
		remaining--
		if remaining == 0 {
			fmt.Println(n)
			return
		}
	}
}
