package main

import "fmt"

func main() {
	var limit int64 = 1000000000000
	var total int64 = 0
	var sides int64 = 3
	for true {
		var before int64 = total
		var k int64 = 1
		var factor int64 = max(int64(1), sides-4)
		for true {
			var root int64 = 2*(sides-2)*k + 1
			if root > limit/root {
				break
			}
			var other int64 = (sides-2)*k + 1
			if 2*limit/factor/factor/k < other {
				break
			}
			total += root*root + factor*factor*k*other/2
			k += 1
		}
		if total == before {
			break
		}
		sides += 2
	}
	fmt.Println(total)
}
