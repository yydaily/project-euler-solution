from collections import Counter
from math import factorial, gcd

MOD = 1001001011


def partitions(n, start=1):
    if not n:
        yield ()
    for k in range(start, n+1):
        for rest in partitions(n-k, k):
            yield (k,) + rest


def solve(n):
    types = []
    for cycles in partitions(n):
        freq = Counter(cycles)
        z = 1 << len(cycles)
        for k, count in freq.items():
            z *= k**count * factorial(count)
        levels = [x & -x for x in cycles]
        types.append((freq, levels, min(levels), pow(z, -1, MOD)))

    powers = [pow(2, i, MOD) for i in range(n*n+2*n+1)]
    total = 0
    for i, (rows, a, low, w) in enumerate(types):
        cells = [sum(gcd(r, c)*m for r, m in rows.items()) for c in range(n+1)]
        for j in range(i+1):
            cols, b, other, v = types[j]
            if low == other:
                free = 1
            elif low < other:
                free = sum(x < other for x in a)
            else:
                free = sum(x < low for x in b)
            orbits = sum(cells[c]*m for c, m in cols.items())
            total += (1 if i == j else 2)*w*v*powers[orbits+free]
    return total % MOD


if __name__ == "__main__":
    print(solve(20))
