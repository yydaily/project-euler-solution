package main

import "fmt"

const modulus int = 10000019

func divisible(length int) int64 {
	ten := make([]int, length)
	ten[0] = 1
	for i := 1; i < length; i++ {
		ten[i] = ten[i-1] * 10 % modulus
	}
	ways := make([]int64, modulus)
	next := make([]int64, modulus)
	ways[0] = 1
	for i := 0; i < (length+1)/2; i++ {
		j := length - 1 - i
		weight := ten[i]
		if i != j {
			weight = (weight + ten[j]) % modulus
		}
		// 沿余数环移动一个权重，长度为 10 的窗口对应数字 0 至 9。
		add := 0
		remove := (modulus - (10*weight)%modulus) % modulus
		var window int64 = 0
		for digit := 1; digit < 11; digit++ {
			window += ways[(modulus-(digit*weight)%modulus)%modulus]
		}
		for k := 0; k < modulus; k++ {
			window += ways[add] - ways[remove]
			next[add] = window
			add += weight
			remove += weight
			if add >= modulus {
				add -= modulus
			}
			if remove >= modulus {
				remove -= modulus
			}
		}
		ways, next = next, ways
	}
	return ways[0]
}

func main() {
	// 不足位数的同奇偶回文可以在两端补零，除去两次计入的全零串。
	fmt.Println(divisible(31) + divisible(32) - 2)
}
