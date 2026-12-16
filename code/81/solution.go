package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("in")
	if err != nil {
		file, err = os.Open("code/81/in")
	}
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var best []int
	rows := bufio.NewScanner(file)
	for rows.Scan() {
		fields := strings.Fields(rows.Text())
		first := len(best) == 0
		if first {
			best = make([]int, len(fields))
		}
		for col, field := range fields {
			cost, err := strconv.Atoi(field)
			if err != nil {
				panic(err)
			}
			if col > 0 && (first || best[col-1] < best[col]) {
				best[col] = best[col-1]
			}
			best[col] += cost
		}
	}
	if err := rows.Err(); err != nil {
		panic(err)
	}
	fmt.Println(best[len(best)-1])
}
