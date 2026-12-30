package main

import "fmt"

const mod int64 = 1000000007

func modPower(base int64, exponent int64) int64 {
	var result int64 = 1
	for exponent > 0 {
		if (exponent & 1) != 0 {
			result = result * base % mod
		}
		base = base * base % mod
		exponent >>= 1
	}
	return result
}

func small(width int, height int) int64 {
	// signedCount 为偶数方块方案数减奇数方块方案数。
	row := make([]int64, height)
	for j := 0; j < height; j++ {
		row[j] = mod - 1
		if j%2 == 1 {
			row[j] = 1
		}
	}
	var signedCount int64 = (mod - int64(height%2)) % mod
	for column := 1; column < width; column++ {
		// Only earlier heights of opposite parity change sign.
		cur, other := signedCount, signedCount
		signedCount = 0
		for j := 0; j < height; j++ {
			next := other + 2*(mod-row[j])
			row[j] = cur % mod
			signedCount += row[j]
			cur, other = next, cur
		}
		signedCount = signedCount % mod
	}
	return ((modPower(int64(height), int64(width)) + signedCount) % mod) * ((mod + 1) / 2) % mod
}

func multiply(a [][]int64, b [][]int64, size int) [][]int64 {
	result := make([][]int64, size)
	for i := range result {
		result[i] = make([]int64, size)
	}
	for i := 0; i < size; i++ {
		for k := 0; k < size; k++ {
			var factor int64 = a[i][k]
			if factor != 0 {
				for j := 0; j < size; j++ {
					result[i][j] += factor * b[k][j]
				}
			}
			// Eight products and a reduced residue fit in signed 64 bits.
			if k%8 == 7 || k+1 == size {
				for j := 0; j < size; j++ {
					result[i][j] %= mod
				}
			}
		}
	}
	return result
}

func power(base [][]int64, exponent int64, size int) [][]int64 {
	result := make([][]int64, size)
	for i := range result {
		result[i] = make([]int64, size)
	}
	for i := 0; i < size; i++ {
		result[i][i] = 1
	}
	for exponent > 0 {
		if (exponent & 1) != 0 {
			result = multiply(result, base, size)
		}
		exponent >>= 1
		if exponent > 0 {
			base = multiply(base, base, size)
		}
	}
	return result
}

func wide(width int64, height int) int64 {
	transition := make([][]int64, height)
	for i := range transition {
		transition[i] = make([]int64, height)
	}
	for j := 0; j < height; j++ {
		for i := 0; i < height; i++ {
			transition[j][i] = 1
			if j > i && (j-i)%2 == 1 {
				transition[j][i] = mod - 1
			}
		}
	}
	var paths [][]int64 = power(transition, width-1, height)
	var signedCount int64 = 0
	for j := 0; j < height; j++ {
		for i := 0; i < height; i++ {
			var value int64 = paths[j][i]
			if i%2 == 0 {
				value = mod - value
			}
			signedCount = (signedCount + value) % mod
		}
	}
	return ((modPower(int64(height), width) + signedCount) % mod) * ((mod + 1) / 2) % mod
}

func tall(width int, height int64) int64 {
	// 固定高度奇偶性后，计数是关于 floor(height/2) 的至多 width 次多项式。
	// 用有限差分和 Newton 插值在目标高度求值。
	parity := int(height % 2)
	diff := make([]int64, width+1)
	for i := 0; i < width+1; i++ {
		diff[i] = small(width, 2*i+parity)
	}
	var result int64 = 0
	var binomial int64 = 1
	for k := 0; k < width+1; k++ {
		result = (result + binomial*diff[0]) % mod
		for i := 0; i < width-k; i++ {
			diff[i] = (diff[i+1] - diff[i] + mod) % mod
		}
		binomial = binomial * ((height/2 - int64(k)) % mod) % mod
		binomial = binomial * modPower(int64(k+1), mod-2) % mod
	}
	return result
}

func main() {
	var big int64 = 1000000000000
	var result int64 = wide(big, 100) - wide(big, 99)
	result += small(10000, 10000) - small(10000, 9999)
	result += tall(100, big) - tall(100, big-1)
	fmt.Println((result + 3*mod) % mod)
}
