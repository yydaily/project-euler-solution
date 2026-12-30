from math import gcd, isqrt


def solve(limit):
    count = limit // 3  # Equilateral triangles.
    for k in (1, 2):
        max_n = isqrt(k * (k + 1) * limit // (2 * (k + 2)))
        for n in range(1, max_n + 1):
            # Mark differences m - n sharing a prime factor with n.
            blocked = bytearray(n)
            remaining, p = n, 2
            while remaining > 1:
                if p * p > remaining:
                    p = remaining
                if remaining % p == 0:
                    blocked[::p] = bytes([1]) * (n // p)
                    while remaining % p == 0:
                        remaining //= p
                p += 1

            last = isqrt((k + 1) * n * n)
            other = (k + 1) * n
            # The reduction factor is constant within each residue class modulo 6.
            for first in range(n + 1, n + 7):
                if gcd(first, n, 6) != 1:
                    continue
                common = gcd(first, k + 1)
                if k == 2 and (first + n) % 2 == 0:
                    common *= 2
                bound = common * limit
                for m in range(first, last + 1, 6):
                    perimeter = (m + n) * (m + other)
                    if perimeter > bound:
                        break
                    if not blocked[m - n]:
                        count += bound // perimeter
    return count


if __name__ == "__main__":
    print(solve(100_000_000))
