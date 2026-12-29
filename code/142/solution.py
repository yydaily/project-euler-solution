from math import gcd, isqrt


def leg_squares(low):
    # Group both squared legs by hypotenuse in [low, 2*low).
    groups = [[] for _ in range(low)]
    high = 2 * low
    for m in range(2, isqrt(high - 1) + 1):
        for n in range(1 + m % 2, m, 2):
            base = m * m + n * n
            if base >= high:
                break
            if gcd(m, n) != 1:
                continue
            first = (low + base - 1) // base * base
            for h in range(first, high, base):
                k = h // base
                groups[h - low].extend(((k * (m * m - n * n))**2, (2 * k * m * n)**2))
    return groups


best = None
low = 1
while best is None or low * low < best:
    for h, legs in enumerate(leg_squares(low), low):
        a = h * h
        if best is not None and a >= best:
            break
        legs.sort()
        for i, c in enumerate(legs):
            for j in range(i):
                d = legs[j]
                b = c + d - a  # x-y
                if b > 0 and (c - d) % 2 == 0 and isqrt(b)**2 == b:
                    total = a + (c - d) // 2
                    if best is None or total < best:
                        best = total
    low *= 2
print(best)
