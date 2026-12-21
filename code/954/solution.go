package main

import (
	"fmt"
)

var w = [...]int{1, 3, 2, 6, 4, 5}
var ban [6][10]int64

func count(length, i int, used int64, need int) int64 {
	if i >= length-1 || i >= 6 {
		if need%7 == 0 {
			return 1
		}
		return 0
	}
	var total int64
	for x := 0; x < 10; x++ {
		if used>>(10*i+x)&1 != 0 {
			continue
		}
		blocked := used | ban[i][x]
		if i+6 >= length-1 {
			total += count(length, i+1, blocked, need-w[i]*x)
		} else {
			for y := x; y < 10; y++ {
				if used>>(10*i+y)&1 != 0 {
					continue
				}
				ways := int64(2)
				if x == y {
					ways = 1
				}
				total += ways * count(length, i+1, blocked|ban[i][y], need-w[i]*(x+y))
			}
		}
	}
	return total
}

func solve(digits int) int64 {
	var total int64
	for r := 1; r <= 6; r++ {
		ban = [6][10]int64{}
		for i := range w {
			for x := 0; x < 10; x++ {
				for j := range w {
					for y := 0; y < 10; y++ {
						if (r+(y-x)*(w[i]-w[j]))%7 == 0 {
							ban[i][x] |= 1 << (10*j + y)
						}
					}
				}
			}
		}
		for length := 1; length <= digits; length++ {
			top := (length - 1) % 6
			for x := 1; x < 10; x++ {
				// Zero cannot move to the leading position.
				used := ban[top][x] &^ ((1 << 60) / 1023)
				total += count(length, 0, used, r-x*w[top])
			}
		}
	}
	return total
}

func main() {
	fmt.Println(solve(13))
}
