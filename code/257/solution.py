from math import gcd, isqrt


def solve(limit):
    count = limit // 3  # Equilateral triangles.
    for k in (1, 2):
        for n in range(1, isqrt(2 * limit) + 1):
            first = n + 1
            last = isqrt((k + 1) * n * n)
            if (first + n) * (first + (k + 1) * n) > k * (k + 1) * limit:
                break
            for m in range(first, last + 1):
                if gcd(m, n) != 1:
                    continue
                common = gcd(m, k + 1)
                if k == 2 and (m + n) % 2 == 0:
                    common *= 2
                perimeter = (m + n) * (m + (k + 1) * n) // common
                count += limit // perimeter
    return count


if __name__ == "__main__":
    print(solve(100_000_000))
