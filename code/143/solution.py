from collections import defaultdict
from math import gcd, isqrt


def torricelli_sums(limit):
    # An edge u < v requires u^2 + uv + v^2 to be a square.
    edges = defaultdict(set)
    for m in range(2, isqrt(3 * limit - 1) + 1):
        for n in range(1, m):
            if m * (m + 2 * n) >= 3 * limit:
                break
            u, v = m * m - n * n, n * (2 * m + n)
            if u >= v or gcd(m, n) != 1:
                continue
            factor = gcd(u, v)  # Either 1 or 3.
            u, v = u // factor, v // factor
            for k in range(1, (limit - 1) // (u + v) + 1):
                edges[k * u].add(k * v)

    sums = set()
    for p, larger in edges.items():
        for q in larger:
            for r in larger.intersection(edges.get(q, ())):
                if p + q + r <= limit:
                    sums.add(p + q + r)
    return sums


print(sum(torricelli_sums(120_000)))
