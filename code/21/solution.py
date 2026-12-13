from math import isqrt


def proper_divisor_sum(n):
    if n < 2:
        return 0

    total = 1
    for d in range(2, isqrt(n) + 1):
        if n % d == 0:
            total += d
            if d * d != n:
                total += n // d
    return total


if __name__ == "__main__":
    limit = 10000
    sums = [0] * limit
    # Start at 2*d to exclude d itself.
    for d in range(1, (limit + 1) // 2):
        for multiple in range(2 * d, limit, d):
            sums[multiple] += d

    total = 0
    for a in range(2, limit):
        b = sums[a]
        # Only a has to be below the limit.
        sum_b = sums[b] if b < limit else proper_divisor_sum(b)
        if a != b and sum_b == a:
            total += a
    print(total)
