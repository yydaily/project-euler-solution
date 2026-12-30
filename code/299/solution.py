from math import isqrt


def count(limit):
    bound = limit - 1
    root = isqrt(bound)
    factor = [0] * (root + 1)
    for p in range(3, root + 1, 2):
        if not factor[p]:
            for m in range(p, root + 1, 2 * p):
                factor[m] = p

    result = 0
    for m in range(1, root + 1, 2):
        square = m * m
        last = isqrt((bound + square) // 2) - m
        coprime = bytearray([1]) * (last + 1)
        value = m
        while value > 1:
            p = factor[value]
            coprime[p::p] = bytes(last // p)
            while value % p == 0:
                value //= p

        # Count coprime n in each interval with the same number of multiples.
        n = 1
        while n <= last:
            copies = bound // (2 * (m + n) ** 2 - square)
            end = isqrt((bound // copies + square) // 2) - m
            result += 2 * copies * coprime.count(1, n, end + 1)
            n = end + 1

        # The symmetric case has cost (m + 2*n)^2 + m^2.
        n = 1
        while n <= last:
            copies = bound // ((m + 2 * n) ** 2 + square)
            if not copies:
                break
            end = (isqrt(bound // copies - square) - m) // 2
            result += copies * coprime.count(1, n, end + 1)
            n = end + 1
    return result


if __name__ == "__main__":
    print(count(10**8))
