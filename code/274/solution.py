from math import isqrt


def solve(limit):
    # Index i represents 2*i+1, so odd multiples are p slots apart.
    size = limit // 2
    composite = bytearray(size)
    for p in range(3, isqrt(limit - 1) + 1, 2):
        if not composite[p // 2]:
            start = p * p // 2
            composite[start::p] = bytes([1]) * len(range(start, size, p))
    # k*p must end in 9 for (k*p+1)/10 to be an integer.
    return sum((k * (2 * i + 1) + 1) // 10 for r, k in ((1, 9), (3, 3), (7, 7), (9, 1))
               for i in range(5 if r == 1 else r // 2, size, 5) if not composite[i])


if __name__ == "__main__":
    print(solve(10**7))
