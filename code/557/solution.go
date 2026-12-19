package main

import (
	"fmt"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func solve(n int64) int64 {
	divisors := make([][]int64, n+1)
	for i := int64(1); i <= n; i++ {
		var d []int64
		for j := int64(1); j <= i; j++ {
			if i*i%j == 0 {
				d = append(d, j)
			}
		}
		for j := len(d) - 2; j >= 0; j-- {
			d = append(d, i*i/d[j])
		}
		divisors[i] = d
	}
	var total int64
	for a := int64(2); a < n; a++ {
		aa := a * a
		for b := int64(1); b <= a*(n-a)/(n+a); b++ {
			w, hi := a*(a+b), aa-b*b
			lo := (w*w-1)/(n*b+w) + 1
			right := divisors[a+b]
			left, end := len(right), len(right)
			for _, u := range divisors[a] {
				if u > hi {
					break
				}
				// Both endpoints move left as u increases.
				for end > 0 && u*right[end-1] > hi {
					end--
				}
				for left > 0 && u*right[left-1] >= lo {
					left--
				}
				for _, v := range right[left:end] {
					d := u * v
					if (aa-d)%b != 0 || gcd(v, aa/u) != 1 {
						continue
					}
					value := w*w/d - w
					if value%b == 0 {
						total += value / b
					}
				}
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(10000)) }
