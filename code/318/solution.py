from math import ceil, log, log1p, sqrt


def solve(limit):
    total = 0
    threshold = limit * log(10)
    for p in range(1, (limit + 1) // 2):
        k = 1
        while 2*p + k <= limit and (k - 1)**2 < 4*p:
            q = p + k
            # Rationalize 1 - (sqrt(q) - sqrt(p))^2 near the boundary.
            gap = (4*p - (k - 1)**2) / (2*sqrt(p*q) + p + q - 1)
            total += ceil(threshold / -log1p(-gap))
            k += 1
    return total


if __name__ == "__main__":
    print(solve(2011))
