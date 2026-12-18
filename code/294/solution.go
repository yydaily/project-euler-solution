package main

import "fmt"

const mod = 1000000000

type block [24 * 23]int64

func join(left, right *block, shift int) *block {
	result := new(block)
	for i, count := range left {
		if count == 0 {
			continue
		}
		a, base := i/23, i%23*shift
		for j := 0; j < (24-a)*23; j++ {
			key := (a+j/23)*23 + (base+j)%23
			result[key] = (result[key] + count*right[j]) % mod
		}
	}
	return result
}

func main() {
	length := int64(1)
	for i := 0; i < 12; i++ {
		length *= 11
	}
	result, part := new(block), new(block)
	result[0] = 1
	for d := 0; d <= 9; d++ {
		part[d*23+d] = 1
	}
	shift := 10
	for length > 0 {
		if length%2 == 1 {
			result = join(result, part, shift)
		}
		length /= 2
		if length > 0 {
			part = join(part, part, shift)
			shift = shift * shift % 23
		}
	}
	fmt.Println(result[23*23])
}
