import numpy as np
from numba import njit

mod = 1000000007


@njit
def signed(width, height):
    # signed_count 为偶数方块方案数减奇数方块方案数。
    row = [0] * height
    for j in range(height):
        row[j] = mod - 1
        if j % 2 == 1:
            row[j] = 1
    signed_count = (mod - (height % 2)) % mod
    for column in range(1, width):
        # Only earlier heights of opposite parity change sign.
        cur = other = signed_count
        signed_count = 0
        for j in range(height):
            next_value = other + 2*(mod - row[j])
            row[j] = cur % mod
            signed_count += row[j]
            cur, other = next_value, cur
        signed_count = signed_count % mod
    return signed_count


def small(width, height):
    signed_count = signed(width, height)
    return ((pow(height, width, mod) + signed_count) % mod) * ((mod + 1) // 2) % mod


def multiply(a, b, size):
    result = np.zeros_like(a)
    # Eight products of reduced residues fit in signed 64 bits.
    for i in range(0, size, 8):
        result += (a[:, i:i+8] @ b[i:i+8]) % mod
    return result % mod


def power(base, exponent, size):
    result = np.zeros((size, size), dtype=np.int64)
    for i in range(size):
        result[i][i] = 1
    while exponent > 0:
        if (exponent & 1) != 0:
            result = multiply(result, base, size)
        exponent >>= 1
        if exponent > 0:
            base = multiply(base, base, size)
    return result


def wide(width, height):
    transition = np.zeros((height, height), dtype=np.int64)
    for j in range(height):
        for i in range(height):
            transition[j][i] = 1
            if j > i and (j - i) % 2 == 1:
                transition[j][i] = mod - 1
    paths = power(transition, width - 1, height)
    signed_count = 0
    for j in range(height):
        for i in range(height):
            value = paths[j][i]
            if i % 2 == 0:
                value = mod - value
            signed_count = (signed_count + value) % mod
    return ((pow(height, width, mod) + signed_count) % mod) * ((mod + 1) // 2) % mod


def tall(width, height):
    # 固定高度奇偶性后，计数是关于 floor(height/2) 的至多 width 次多项式。
    # 用有限差分和 Newton 插值在目标高度求值。
    parity = (height % 2)
    diff = [0] * (width + 1)
    for i in range(width + 1):
        diff[i] = small(width, 2 * i + parity)
    result = 0
    binomial = 1
    for k in range(width + 1):
        result = (result + binomial * diff[0]) % mod
        for i in range(width - k):
            diff[i] = (diff[i + 1] - diff[i] + mod) % mod
        binomial = binomial * ((height // 2 - k) % mod) % mod
        binomial = binomial * pow(k + 1, -1, mod) % mod
    return result


def main():
    big = 1000000000000
    result = wide(big, 100) - wide(big, 99)
    result += small(10000, 10000) - small(10000, 9999)
    result += tall(100, big) - tall(100, big - 1)
    print((result + 3 * mod) % mod)


if __name__ == "__main__":
    main()
