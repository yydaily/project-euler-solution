from math import gcd, isqrt


def solve(limit):
    total = 0
    for s in (1, -1):
        for q in range(1, isqrt(8 * limit) + 1):
            # p/q = (a-b)/c, with b >= c and 4*cos(A) = s.
            factor = 2 if q % 2 == 0 else 1
            start = (-s * q) // 4 + 1
            end = isqrt((4 - s) * q * q // 2) - q
            end = min(end, 15 * factor * limit // ((4 + s) * q) - q)
            for p in range(start, end + 1):
                g = factor * gcd(4 * p + s * q, 15)
                perimeter = (4 + s) * q * (q + p)
                if perimeter > limit * g or gcd(p, q) != 1:
                    continue
                perimeter //= g
                k = limit // perimeter
                total += perimeter * k * (k + 1) // 2
    return total


if __name__ == "__main__":
    print(solve(10000000))
