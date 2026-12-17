from math import comb


def comparisons(n):
    total = 0
    for k in range(2, n // 2 + 1):
        splits = comb(2 * k, k)
        # Remove the Catalan number of pairs ordered componentwise.
        total += comb(n, 2 * k) * (splits // 2 - splits // (k + 1))
    return total


if __name__ == "__main__":
    print(comparisons(12))
