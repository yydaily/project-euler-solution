from math import comb


def expected(n, m):
    # Count compositions where at most one part is <= t.
    total = 0
    for t in range((n - m) // (m - 1) + 1):
        a = comb(n - 1 - (m - 1) * t, m - 1)
        b = comb(max(0, n - 1 - m * t), m - 1)
        total += m * a - (m - 1) * b
    return total / comb(n - 1, m - 1)


if __name__ == "__main__":
    print(f"{expected(10**7, 100):.5f}")
