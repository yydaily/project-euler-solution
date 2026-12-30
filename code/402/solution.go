package main

import "fmt"

const mod int64 = 1000000000

func gcd(a int, b int) int {
	for b != 0 {
		r := a % b
		a = b
		b = r
	}
	return a
}

func coefficients() [25][4]int64 {
	// Add each term where its remainder indicator first becomes true.
	var table [25][4]int64
	for a := 1; a <= 24; a++ {
		for b := 1; b <= 24; b++ {
			first := gcd(6*gcd(4, 6+a), 2*(7+3*a+b))
			for c := 1; c <= 24; c++ {
				weight := int64(gcd(first, 1+a+b+c))
				hi := max(a, b, c)
				mid := a + b + c - min(a, b, c) - hi
				table[0][3] += weight
				table[a][2] += weight
				table[b][2] += weight
				table[c][2] += weight
				table[mid][1] += weight
				table[hi][1] += 2 * weight
				table[hi][0] += weight
			}
		}
	}
	for r := 1; r < 24; r++ {
		for j := 0; j < 4; j++ {
			table[r][j] += table[r-1][j]
		}
	}
	return table
}

var coeff = coefficients()

func sumGcd(n int64) int64 {
	var total int64
	for j := 3; j >= 0; j-- {
		total = (total*(n/24) + coeff[n%24][j]) % mod
	}
	return total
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
					result[i][j] = (result[i][j] + factor*b[k][j]) % mod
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

func main() {
	var limit int64 = 1234567890123
	// F_i 模 24 的周期是 24。固定下标模 24 后，S(F_i) 是 F_i 的三次多项式。
	// 每隔 24 项，特征根为 u^j (-3 <= j <= 3)，其中 u+1/u=L_24。
	// 求前缀和再乘一个 (x-1)，得到 8 阶递推。
	var trace int64 = 103682
	poly := make([]int64, 9)
	poly[0] = 1
	poly[1] = mod - 2
	poly[2] = 1
	degree := 2
	var previous int64 = 2
	var current int64 = trace
	for j := 1; j < 4; j++ {
		next := make([]int64, 9)
		for k := 0; k < degree+1; k++ {
			next[k] = (next[k] + poly[k]) % mod
			next[k+1] = (next[k+1] + (mod-current)*poly[k]) % mod
			next[k+2] = (next[k+2] + poly[k]) % mod
		}
		poly = next
		degree += 2
		var following int64 = (trace*current - previous + mod) % mod
		previous = current
		current = following
	}
	initial := make([]int64, 8)
	remainder := int(limit % 24)
	var a int64 = 1
	var b int64 = 1
	var sum int64 = 0
	for i := 2; i < remainder+7*24+1; i++ {
		sum = (sum + sumGcd(b)) % mod
		if i%24 == remainder {
			initial[(i-remainder)/24] = sum
		}
		var next int64 = (a + b) % (24 * mod)
		a = b
		b = next
	}
	shift := make([][]int64, 8)
	for i := range shift {
		shift[i] = make([]int64, 8)
	}
	for i := 0; i < 7; i++ {
		shift[i][i+1] = 1
	}
	for i := 0; i < 8; i++ {
		shift[7][i] = (mod - poly[i]) % mod
	}
	var jump [][]int64 = power(shift, limit/24, 8)
	var result int64 = 0
	for i := 0; i < 8; i++ {
		result = (result + jump[0][i]*initial[i]) % mod
	}
	fmt.Println(result)
}
