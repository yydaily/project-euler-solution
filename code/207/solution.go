package main

import "fmt"

func main() {
	// Exactly p perfect partitions for 2^p - 1 <= count <= 2^(p+1) - 2.
	for p := int64(1); ; p++ {
		count := max((int64(1)<<p)-1, 12345*p+1)
		if count <= (int64(1)<<(p+1))-2 {
			fmt.Println(count * (count + 1))
			return
		}
	}
}
