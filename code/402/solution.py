from math import gcd

mod = 1000000000


def coefficients():
    # Add each term where its remainder indicator first becomes true.
    table = [[0] * 4 for _ in range(25)]
    for a in range(1, 25):
        for b in range(1, 25):
            first = gcd(6 * gcd(4, 6 + a), 2 * (7 + 3 * a + b))
            for c in range(1, 25):
                weight = gcd(first, 1 + a + b + c)
                lo, mid, hi = sorted((a, b, c))
                table[0][3] += weight
                for r in (lo, mid, hi):
                    table[r][2] += weight
                table[mid][1] += weight
                table[hi][1] += 2 * weight
                table[hi][0] += weight
    for r in range(1, 24):
        for j in range(4):
            table[r][j] += table[r-1][j]
    return table


coeff = coefficients()


def sum_gcd(n):
    h, r = divmod(n, 24)
    total = 0
    for value in reversed(coeff[r]):
        total = (total * h + value) % mod
    return total


def multiply(a, b, size):
    result = [[0] * size for _ in range(size)]
    for i in range(size):
        for k in range(size):
            factor = a[i][k]
            if factor != 0:
                for j in range(size):
                    result[i][j] = (result[i][j] + factor * b[k][j]) % mod
    return result


def power(base, exponent, size):
    result = [[0] * size for _ in range(size)]
    for i in range(size):
        result[i][i] = 1
    while exponent > 0:
        if (exponent & 1) != 0:
            result = multiply(result, base, size)
        exponent >>= 1
        if exponent > 0:
            base = multiply(base, base, size)
    return result


def main():
    limit = 1234567890123
    # F_i 模 24 的周期是 24。固定下标模 24 后，S(F_i) 是 F_i 的三次多项式。
    # 每隔 24 项，特征根为 u^j (-3 <= j <= 3)，其中 u+1/u=L_24。
    # 求前缀和再乘一个 (x-1)，得到 8 阶递推。
    trace = 103682
    poly = [0] * 9
    poly[0] = 1
    poly[1] = mod - 2
    poly[2] = 1
    degree = 2
    previous = 2
    current = trace
    for j in range(1, 4):
        next = [0] * 9
        for k in range(degree + 1):
            next[k] = (next[k] + poly[k]) % mod
            next[k + 1] = (next[k + 1] + (mod - current) * poly[k]) % mod
            next[k + 2] = (next[k + 2] + poly[k]) % mod
        poly = next
        degree += 2
        following = (trace * current - previous + mod) % mod
        previous = current
        current = following
    initial = [0] * 8
    remainder = (limit % 24)
    a = 1
    b = 1
    sum = 0
    for i in range(2, remainder + 7 * 24 + 1):
        sum = (sum + sum_gcd(b)) % mod
        if i % 24 == remainder:
            initial[(i - remainder) // 24] = sum
        next = (a + b) % (24 * mod)
        a = b
        b = next
    shift = [[0] * 8 for _ in range(8)]
    for i in range(7):
        shift[i][i + 1] = 1
    for i in range(8):
        shift[7][i] = (mod - poly[i]) % mod
    jump = power(shift, limit // 24, 8)
    result = 0
    for i in range(8):
        result = (result + jump[0][i] * initial[i]) % mod
    print(result)


if __name__ == "__main__":
    main()
