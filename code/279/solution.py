from math import gcd, isqrt


def solve(limit):
    total = limit // 3  # Equilateral triangles.
    # 60 degrees: perimeter 3*n*(n+m), possibly reduced by 3.
    for n in range(2, isqrt(limit) + 1):
        for m in range(1, min(n, limit // n - n + 1)):
            p = n * (n + m)
            if (n - m) % 3:
                p *= 3
            if p <= limit and gcd(m, n) == 1:
                total += limit // p

    # 90 degrees: Euclid's parametrization.
    for m in range(2, isqrt(limit // 2) + 1):
        for n in range(1 + m % 2, min(m, limit // (2*m) - m + 1), 2):
            if gcd(m, n) == 1:
                total += limit // (2*m*(m + n))

    # 120 degrees: use the orientation with m-n not divisible by 3.
    for m in range(2, isqrt(limit // 2) + 1):
        for n in range(1, m):
            p = (2*m + n) * (m + n)
            if p > limit:
                break
            if (m - n) % 3 and gcd(m, n) == 1:
                total += limit // p
    return total


if __name__ == "__main__":
    print(solve(10**8))
