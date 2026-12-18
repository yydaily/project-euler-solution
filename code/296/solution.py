def solve(limit):
    # Remove gcd(x,s) > 1 via inclusion-exclusion over divisors of s.
    bound = limit // 3
    mu = [0, 1] + [0] * (bound - 1)
    for d in range(1, bound + 1):
        for i in range(2 * d, bound + 1, d):
            mu[i] -= mu[d]
    total = 0
    for t in range(2, bound + 1):
        for d in range(1, bound // t + 1):
            if not mu[d]:
                continue
            budget = limit // (t * d)
            ways = 0
            for g in range(2, 2 * budget // 3 + 1):
                low = max(1, 2 * g - budget)
                if t < g:
                    for x in range(1, t // 2 + 1):
                        ways += max(0, g * x // t - low + 1)
                else:
                    for k in range(low, g // 2 + 1):
                        ways += t // 2 + 1 - (k * t + g - 1) // g
            total += mu[d] * ways
    return total


if __name__ == "__main__":
    print(solve(100000))
