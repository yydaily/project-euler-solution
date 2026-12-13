package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
)

func nameValue(name string) int {
	value := 0
	for _, letter := range name {
		value += int(letter - 'A' + 1)
	}
	return value
}

func main() {
	data, err := os.ReadFile("in")
	if os.IsNotExist(err) {
		data, err = os.ReadFile("code/22/in")
	}
	if err != nil {
		log.Fatal(err)
	}

	// Accept both quoted, comma-separated names and one name per line.
	text := strings.NewReplacer(`"`, "", ",", " ").Replace(string(data))
	names := strings.Fields(text)
	sort.Strings(names)

	total := 0
	for i, name := range names {
		total += (i + 1) * nameValue(name)
	}
	fmt.Println(total)
}
