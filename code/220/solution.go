package main

import "fmt"

func main() {
	var steps, size int64 = 1_000_000_000_000, 1
	var u, v int64 = 0, 1
	for size < steps {
		u, v = u+v, v-u
		size *= 2
	}
	var x, y int64
	for steps < size {
		// Endpoint of the first half, in the current orientation.
		a, b := (u-v)/2, (u+v)/2
		if steps > size/2 {
			// Walk backward from the endpoint and rotate the shorter curve left.
			x, y = x+u, y+v
			steps = size - steps
			u, v = -b, a
		} else {
			u, v = a, b
		}
		size /= 2
	}
	fmt.Printf("%d,%d\n", x+u, y+v)
}
