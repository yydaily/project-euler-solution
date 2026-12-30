def floor_sum(n, m, a, b):
    # Sum floor((a*i + b) / m) for 0 <= i < n.
    total = 0
    while True:
        q, a = divmod(a, m)
        total += n * (n - 1) // 2 * q
        q, b = divmod(b, m)
        total += n * q
        y = a * n + b
        if y < m:
            return total
        n, b = divmod(y, m)
        a, m = m, a


def solve(limit):
    # Remove gcd(x,s) > 1 via inclusion-exclusion over divisors of s.
    bound = limit // 3
    mu = [0, 1] + [0] * (bound - 1)
    for d in range(1, bound + 1):
        for i in range(2 * d, bound + 1, d):
            mu[i] -= mu[d]
    for d in range(1, bound + 1):
        mu[d] += mu[d - 1]
    total = 0
    for t in range(2, bound + 1):
        cap = limit // t
        for g in range(2, 2 * cap // 3 + 1):
            # Group consecutive k with the same upper bound on d.
            high = g // 2
            while high:
                d = cap // (2 * g - high)
                if d == 0:
                    break
                low = max(1, 2 * g - cap // d)
                if mu[d]:
                    total += mu[d] * floor_sum(high - low + 1, g, t, g * (t // 2 + 1) - high * t)
                high = low - 1
    return total


if __name__ == "__main__":
    print(solve(100000))
