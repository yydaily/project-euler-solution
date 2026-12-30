from math import isqrt

MOD = 982451653


def solve(n):
    # k is the first block not completely covered, possibly starting at n+1.
    k = (isqrt(8 * n + 17) - 3) // 2
    start = k * (k + 3) // 2
    cut = k + 2 - (n - start)
    fact, omitted, partial, twice = 1, 0, 0, 2
    for j in range(2, k + 3):
        # Both sums use (j-1)! when the newly added factor is omitted.
        omitted = (j * omitted + fact) % MOD
        if j >= cut:
            partial = (j * partial + fact) % MOD
        updated = fact * j % MOD
        if j < k + 2:
            # Twice the exceptional product is (j-1)! + j!.
            twice = (twice + (j - 2) * (2 * omitted + fact + updated)) % MOD
        fact = updated
    return (twice * ((MOD + 1) // 2) + k * partial) % MOD


if __name__ == "__main__":
    print(solve(10**14))
