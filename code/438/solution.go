package main

import "fmt"

var order = [7]int{3, 4, 2, 5, 1, 6, 0}
var factorial = [8]int{1, 1, 2, 6, 24, 120, 720, 5040}
var choose [8][8]int
var z, weight [8]int

func score() int64 {
	var value int64
	for i, w := range weight {
		if w == 0 {
			derivative := 0
			for j, v := range weight {
				if j != i {
					derivative += v * (420 / (i - j))
				}
			}
			if derivative >= 0 {
				return 0
			}
		}
		value += int64(w) * int64(362880/(i+2))
	}
	return value/5040 - 1
}

func extend(depth, remaining int) int64 {
	if depth == 7 {
		weight[7] = remaining
		return score()
	}
	i, step := order[depth], factorial[depth]
	direction := -1
	if i < order[0] {
		direction = 1
	}
	residue := 0
	for j := 1; j <= depth; j++ {
		residue -= choose[depth][j] * z[i+direction*j]
	}
	first := (residue%step + step) % step
	var total int64
	for v := first; choose[7][i]*v < remaining; v += step {
		z[i] = v
		weight[i] = choose[7][i] * v
		total += extend(depth+1, remaining-weight[i])
	}
	return total
}

func main() {
	for i := 0; i <= 7; i++ {
		choose[i][0], choose[i][i] = 1, 1
		for j := 1; j < i; j++ {
			choose[i][j] = choose[i-1][j-1] + choose[i-1][j]
		}
	}
	fmt.Println(extend(0, 5040))
}
