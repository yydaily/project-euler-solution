from math import comb


def expected(n, m):
    def subtotal(step):
        # On the nonzero range, the binomial coefficient has degree m - 1.
        size = (n - m) // step + 1
        row = [comb(n - 1 - step * t, m - 1) for t in range(min(size, m))]
        total = 0
        for j in range(len(row)):
            total += row[0] * comb(size, j + 1)
            row = [b - a for a, b in zip(row, row[1:])]
        return total

    # Count compositions where at most one part is <= t.
    total = m * subtotal(m - 1) - (m - 1) * subtotal(m)
    return total / comb(n - 1, m - 1)


if __name__ == "__main__":
    print(f"{expected(10**7, 100):.5f}")
