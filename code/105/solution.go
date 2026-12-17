package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
	"sort"
	"strconv"
	"strings"
)

func special(a []int) bool {
	sort.Ints(a)
	small, large := a[0], 0
	for k := 1; 2*k < len(a); k++ {
		small += a[k]
		large += a[len(a)-k]
		if small <= large {
			return false
		}
	}

	sums := big.NewInt(1) // Only the empty subset has been seen.
	var shifted, overlap big.Int
	for _, x := range a {
		shifted.Lsh(sums, uint(x))
		if overlap.And(sums, &shifted).Sign() != 0 {
			return false
		}
		sums.Or(sums, &shifted)
	}
	return true
}

func main() {
	input, err := os.Open("in")
	if err != nil {
		input, err = os.Open("code/105/in")
	}
	if err != nil {
		panic(err)
	}
	defer input.Close()

	answer := 0
	rows := bufio.NewScanner(input)
	for rows.Scan() {
		if rows.Text() == "" {
			continue
		}
		var a []int
		total := 0
		for _, field := range strings.Split(rows.Text(), ",") {
			x, err := strconv.Atoi(field)
			if err != nil {
				panic(err)
			}
			a = append(a, x)
			total += x
		}
		if special(a) {
			answer += total
		}
	}
	if err := rows.Err(); err != nil {
		panic(err)
	}
	fmt.Println(answer)
}
