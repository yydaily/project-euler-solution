package main

import "fmt"

func main() {
	const prefix = "UDDDUdddDDUDDddDdDddDDUDDdUUDd"
	var start, step, value, stride int64 = 0, 1, 0, 1
	for _, op := range prefix {
		var residue, scale, offset int64
		switch op {
		case 'D':
			residue, scale, offset = 0, 1, 0
		case 'U':
			residue, scale, offset = 1, 4, 2
		case 'd':
			residue, scale, offset = 2, 2, -1
		}
		// The inverse of a nonzero residue modulo 3 is itself.
		t := (residue + 3 - value%3) * (stride % 3) % 3
		start += t * step
		step *= 3
		value = (scale*(value+t*stride) + offset) / 3
		stride *= scale
	}
	const limit = 1000000000000000
	if start <= limit {
		start += ((limit-start)/step + 1) * step
	}
	fmt.Println(start)
}
