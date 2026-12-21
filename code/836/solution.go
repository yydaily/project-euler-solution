package main

import (
	"fmt"
	"strings"
)

func solve() string {
	words := "affine plane radically integral local field open oriented line section jacobian orthogonal kernel embedding"
	var answer strings.Builder
	for _, word := range strings.Fields(words) {
		answer.WriteByte(word[0])
	}
	return answer.String()
}

func main() {
	fmt.Println(solve())
}
