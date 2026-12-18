package main

import "fmt"

func distribution(dice, sides int) []int64 {
	ways := []int64{1}
	for i := 0; i < dice; i++ {
		next := make([]int64, len(ways)+sides)
		for score, count := range ways {
			for face := 1; face <= sides; face++ {
				next[score+face] += count
			}
		}
		ways = next
	}
	return ways
}

func main() {
	peter, colin := distribution(9, 4), distribution(6, 6)
	var wins, lower, peterTotal int64
	for s, count := range peter {
		wins += count * lower // Add equal scores only after counting wins.
		lower += colin[s]
		peterTotal += count
	}
	fmt.Printf("%.7f\n", float64(wins)/float64(peterTotal*lower))
}
