from math import gcd, isqrt
from itertools import combinations


def count(limit):
    heights = [None] * limit
    for m in range(2, isqrt(limit - 1) + 1):
        for n in range(1 + m % 2, m, 2):
            c = m*m + n*n
            if c >= limit:
                break
            if gcd(m, n) != 1:
                continue
            a, b = m*m - n*n, 2*m*n
            for width, height in ((a, b), (b, a)):
                for k in range(1, (limit - 1) // c + 1):
                    w = k * width
                    if heights[w] is None:
                        heights[w] = []
                    heights[w].append(k * height)
    return sum(a * b % (a + b) == 0 for group in heights if group
               for a, b in combinations(group, 2))


if __name__ == "__main__":
    print(count(10**6))
