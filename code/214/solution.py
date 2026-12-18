from array import array
from math import isqrt


def solve(limit, length):
    # Index i represents 2*i+1. Mark each odd composite with an odd prime divisor.
    size = limit // 2
    weight = array("H", [0]) * size
    for p in range(3, isqrt(limit - 1) + 1, 2):
        if not weight[p // 2]:
            start = p * p // 2
            weight[start::p] = array("H", [p]) * ((size - 1 - start) // p + 1)

    total = 2 if limit > 2 and length == 2 else 0
    for i in range(1, size):
        n = 2 * i + 1
        p = weight[i]
        if p:
            # Both smaller entries already hold additive weights.
            weight[i] = weight[p // 2] + weight[(n // p) // 2]
        else:
            # n-1 = 2^a * odd, and the chain of an odd prime has length w(n)+2.
            m = n - 1
            a = (m & -m).bit_length() - 1
            weight[i] = a + weight[m >> (a + 1)]
            if weight[i] + 2 == length:
                total += n
    return total


if __name__ == "__main__":
    print(solve(40_000_000, 25))
