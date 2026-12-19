from fractions import Fraction
from math import factorial


def partitions(n, largest):
    if not n:
        yield ()
    for k in range(min(n, largest), 0, -1):
        for tail in partitions(n - k, k):
            yield (k,) + tail


def expectation(n):
    triples = n * (n - 1) * (n - 2) // 6
    result = Fraction()
    for rows in partitions(n, n):
        if len(rows) == 1:  # The stationary eigenvalue is 1.
            continue
        hooks, first, second = 1, 0, 0
        for i, width in enumerate(rows):
            for j in range(width):
                below = sum(w > j for w in rows[i+1:])
                hooks *= width - j + below
                first += j - i
                second += (j - i)**2
        dim = factorial(n) // hooks
        # gap = 6 * triples * (1 - eigenvalue), with multiplicity dim**2.
        gap = 5*triples - (n-2)*first - second + n*(n-1)//2
        result += Fraction(6*triples * dim**2, gap)
    return result


if __name__ == "__main__":
    print(round(expectation(11)))
