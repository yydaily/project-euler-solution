from math import isqrt

# Bits from low to high follow the rows, left to right. 7 uses four segments.
MASK = [119, 36, 93, 109, 46, 107, 123, 39, 127, 111]
COMMON = [[2 * bin(a & b).count("1") for b in MASK] for a in MASK]


def saved(a, b):
    total = 0
    while b:
        total += COMMON[a % 10][b % 10]
        a //= 10
        b //= 10
    return total


def solve():
    first, end = 10000001, 20000000
    odd = bytearray(b"\x01") * ((end - first + 1) // 2)
    small = bytearray(isqrt(end) + 1)
    for p in range(3, len(small), 2):
        if small[p]:
            continue
        for j in range(p*p, len(small), 2*p):
            small[j] = 1
        start = ((first + p - 1) // p | 1) * p
        index = (start - first) // 2
        odd[index::p] = bytes((len(odd) - 1 - index) // p + 1)

    digits = [0] * 10000
    for i in range(1, len(digits)):
        digits[i] = digits[i // 10] + i % 10
    tail = [0] * 73
    for i in range(10, len(tail)):
        tail[i] = saved(i, digits[i]) + tail[digits[i]]

    # The first digit sum has at most two digits, so only the last two overlap.
    cost = [[saved(i, s) + tail[s] for i in range(100)] for s in range(73)]
    total = 0
    index = odd.find(1)
    while index != -1:
        p = first + 2 * index
        s = digits[p // 10000] + digits[p % 10000]
        total += cost[s][p % 100]
        index = odd.find(1, index + 1)
    return total


if __name__ == "__main__":
    print(solve())
