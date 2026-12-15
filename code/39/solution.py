from math import gcd, isqrt

limit = 1000
counts = [0] * (limit + 1)

# Euclid's formula gives perimeter 2m(m+n). Coprime m > n of
# opposite parity generate each primitive right triangle once.
for m in range(2, isqrt(limit // 2) + 1):
    for n in range(1 + m % 2, m, 2):
        perimeter = 2 * m * (m + n)
        if perimeter > limit:
            break
        if gcd(m, n) != 1:
            continue

        # Scaling all three sides scales the perimeter by the same factor.
        for p in range(perimeter, limit + 1, perimeter):
            counts[p] += 1

print(counts.index(max(counts)))
