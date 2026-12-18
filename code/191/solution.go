package main

import "fmt"

func main() {
	// Index by days late (0 or 1) and trailing absences (0, 1 or 2).
	var ways [2][3]int64
	ways[0][0] = 1
	for day := 0; day < 30; day++ {
		var next [2][3]int64
		for late, row := range ways {
			sum := row[0] + row[1] + row[2]
			next[late][0] += sum // On time
			next[late][1] = row[0]
			next[late][2] = row[1]
			if late == 0 {
				next[1][0] += sum
			} // First late day
		}
		ways = next
	}
	var total int64
	for _, row := range ways {
		total += row[0] + row[1] + row[2]
	}
	fmt.Println(total)
}
