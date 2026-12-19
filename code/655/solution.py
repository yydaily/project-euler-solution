import numpy as np


def divisible(length, modulus):
    ways = np.zeros(modulus, dtype=np.int64)
    ways[0] = 1
    for i in range((length + 1) // 2):
        j = length - 1 - i
        weight = pow(10, i, modulus)
        if i != j:
            weight = (weight + pow(10, j, modulus)) % modulus
        # np.roll 按余数循环平移。依次合并 2、4、5、10 种数字选择。
        pairs = ways + np.roll(ways, weight)
        five = pairs + np.roll(pairs, 2 * weight) + np.roll(ways, 4 * weight)
        ways = five + np.roll(five, 5 * weight)
    return int(ways[0])


# 需要 NumPy；两端补零覆盖较短回文，全零串在每种奇偶性中各出现一次。
print(divisible(31, 10000019) + divisible(32, 10000019) - 2)
