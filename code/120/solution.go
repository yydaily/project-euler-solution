package main

import "fmt"

func main() {
	const n = 1000
	const half = n / 2
	// Sum a(a-1) and subtract a once more for every even a.
	fmt.Println(n*(n-1)*(n+1)/3 - half*(half+1))
}
