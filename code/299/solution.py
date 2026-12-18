from math import gcd, isqrt


def count(limit):
    bound = limit - 1
    result = 0
    for m in range(1, isqrt(bound) + 1, 2):
        # The symmetric case costs an additional m^2 + 2*n^2.
        last = isqrt((bound + m * m) // 2) - m
        for n in range(1, last + 1):
            if gcd(m, n) == 1:
                base = m * m + 2 * n * n
                cost = base + 4 * m * n
                result += 2 * (bound // cost) + bound // (cost + base)
    return result


if __name__ == "__main__":
    print(count(10**8))
