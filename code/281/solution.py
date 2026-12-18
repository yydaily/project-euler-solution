from math import comb, gcd

LIMIT = 10**15


def arrangements(m, n):
    ways = 1
    for k in range(2, m + 1):
        ways *= comb(k * n, n)
    return ways


def solve():
    total = 0
    m = 2
    while arrangements(m, 1) <= m * LIMIT:
        n = 1
        while arrangements(m, n) <= m * n * LIMIT:
            # A rotation fixing a coloring has order d dividing n.
            fixed = sum(arrangements(m, gcd(n, j)) for j in range(n))
            # j indexes rotations by multiples of m slices.
            count = fixed // (m * n)
            if count <= LIMIT:
                total += count
            n += 1
        m += 1
    return total


if __name__ == "__main__":
    print(solve())
