from collections import defaultdict
from math import gcd


def solve(n):
    fractions = [(a, b) for b in range(1, n+1)
                 for a in range(1-b, b) if gcd(a, b) == 1]
    points = []
    for a, b in fractions:
        for c, d in fractions:
            x, y, z = a*d, c*b, b*d
            if x*x+y*y < z*z:
                points.append((x*z, y*z, x*x+y*y+z*z))

    total = 0
    for x, y, z in points:
        if not 0 <= x <= y:
            continue
        orbit = 1 if y == 0 else (4 if x == 0 or x == y else 8)
        counts = defaultdict(int)
        for a, b, c in points:
            u, v = a*z-x*c, b*z-y*c
            if u == v == 0:
                continue
            scale = gcd(u, v)
            if u < 0 or (u == 0 and v < 0):
                scale = -scale
            counts[u//scale, v//scale] += 1
        total += orbit * sum(k*(k-1) for k in counts.values())
    return total


if __name__ == "__main__":
    print(solve(12))
