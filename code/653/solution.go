package main

import (
	"fmt"
)

func distance(length int64, n, j int) int64 {
	west := 0
	r := int64(6563116)
	for i := 0; i < n; i++ {
		if r > 10000000 {
			west++
		}
		r = r * r % 32745673
	}
	backwards := j <= west
	rank := j - west
	if backwards {
		rank = west - j + 1
	}
	var x int64
	r = 6563116
	for i := 0; i < n; i++ {
		x += r%1000 + 1
		if (r > 10000000) == backwards {
			rank--
			if rank == 0 {
				if !backwards {
					x = -x
				}
				return length - int64(20*j-10) + x
			}
		}
		r = r * r % 32745673
	}
	panic("invalid marble index")
}
func main() { fmt.Println(distance(1000000000, 1000001, 500001)) }
