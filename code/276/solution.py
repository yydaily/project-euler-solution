from functools import lru_cache
from math import comb

# Coefficients of 1 / ((1-x)(1-x^2)(1-x^3)(1-x^4)).
ways = [1] + [0] * 47
for step in range(1, 5):
    for i in range(step, len(ways)):
        ways[i] += ways[i-step]


def triangles(n):
    if n < 3:
        return 0
    q, r = divmod(n - 3, 12)
    a, b, c, d = ways[r::12]
    return a + (b-a)*q + (c-2*b+a)*comb(q, 2) + (d-3*c+3*b-a)*comb(q, 3)


@lru_cache(None)
def primitive(n):
    total = triangles(n)
    left = 2
    while left <= n // 3:
        q = n // left
        right = n // q
        total -= (right - left + 1) * primitive(q)
        left = right + 1
    return total


if __name__ == "__main__":
    print(primitive(10**7))
