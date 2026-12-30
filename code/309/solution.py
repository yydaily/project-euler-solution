from array import array
from itertools import combinations
from math import gcd, isqrt


def ladders(limit):
    for m in range(2, isqrt(limit - 1) + 1):
        for n in range(1 + m % 2, m, 2):
            c = m*m + n*n
            if c >= limit:
                break
            if gcd(m, n) != 1:
                continue
            a, b = m*m - n*n, 2*m*n
            for k in range(1, (limit - 1) // c + 1):
                yield k * a, k * b


def count(limit):
    # Count both orientations and reserve one contiguous range per width.
    offsets = array('I', [0]) * (limit + 1)
    for a, b in ladders(limit):
        offsets[a] += 1
        offsets[b] += 1
    for w in range(1, limit + 1):
        offsets[w] += offsets[w - 1]
    heights = array('I', [0]) * offsets[limit]
    for a, b in ladders(limit):
        offsets[a] -= 1
        offsets[b] -= 1
        heights[offsets[a]] = b
        heights[offsets[b]] = a

    # The descending cursors now mark the beginnings of the groups.
    result = 0
    for w in range(1, limit):
        start, end = offsets[w], offsets[w + 1]
        if end - start >= 2:
            for a, b in combinations(heights[start:end], 2):
                if a * b % (a + b) == 0:
                    result += 1
    return result


if __name__ == "__main__":
    print(count(10**6))
