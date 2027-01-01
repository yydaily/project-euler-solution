package main

import "fmt"

func solve(index int) string {
	losing := []int64{1}
	// Strict prefix minima, stored as numerator and denominator indices.
	type record struct{ i, j int }
	var records []record
	a, b := int64(1), int64(1)
	i, j := 0, 0
	for t := 2; t <= index; t++ {
		num, den := int64(0), int64(1)
		if len(records) > 0 {
			top := records[len(records)-1]
			num, den = losing[top.i], losing[top.j]
		}
		first := i
		losing = losing[:i+1]
		for ; ; i++ {
			x := losing[i]
			if x*b > a*losing[j] {
				if num == 0 || x*den < num*losing[j] {
					records = append(records, record{i, j})
					num, den = x, losing[j]
				}
				j++
				if j > first {
					break
				}
			} else {
				first = i
			}
			losing = append(losing, x+losing[j])
		}
		// At equality the previous step size still suffices. Resume here.
		top := records[len(records)-1]
		records = records[:len(records)-1]
		i, j = top.i, top.j
		a, b = num, den
	}
	return fmt.Sprintf("%.10f", float64(a)/float64(b))
}

func main() {
	fmt.Println(solve(123456))
}
