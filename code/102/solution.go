package main

import (
	"bufio"
	"fmt"
	"os"
)

type point struct{ x, y int }

func cross(a, b point) int { return a.x*b.y - a.y*b.x }

func containsOrigin(a, b, c point) bool {
	ab, bc, ca := cross(a, b), cross(b, c), cross(c, a)
	return (ab > 0 && bc > 0 && ca > 0) || (ab < 0 && bc < 0 && ca < 0)
}

func main() {
	input, err := os.Open("in")
	if err != nil {
		input, err = os.Open("code/102/in")
	}
	if err != nil {
		panic(err)
	}
	defer input.Close()

	count := 0
	rows := bufio.NewScanner(input)
	for rows.Scan() {
		if rows.Text() == "" {
			continue
		}
		var a, b, c point
		if _, err := fmt.Sscanf(rows.Text(), "%d,%d,%d,%d,%d,%d", &a.x, &a.y, &b.x, &b.y, &c.x, &c.y); err != nil {
			panic(err)
		}
		if containsOrigin(a, b, c) {
			count++
		}
	}
	if err := rows.Err(); err != nil {
		panic(err)
	}
	fmt.Println(count)
}
