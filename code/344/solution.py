from math import comb


def count(total, active, free, mod):
    # At each bit the active gaps must contribute an even number of ones.
    size = active + free
    choices = [0] * (size + 1)
    for a in range(0, active + 1, 2):
        for b in range(free + 1):
            choices[a + b] += comb(active, a) * comb(free, b)
    choices = [v % mod for v in choices]

    dp = [1] + [0] * size
    while total:
        nxt = [0] * (size + 1)
        for carry, ways in enumerate(dp):
            for ones in range((total - carry) & 1, size + 1, 2):
                nxt[(carry + ones) // 2] += ways * choices[ones]
        dp = [v % mod for v in nxt]
        total //= 2
    return dp[0]


def wins(n, c, mod):
    # For even c the leftmost gap is active.
    gaps = n - c - 1
    k = c // 2 + 1
    ordinary = count(gaps, k, k, mod)
    shifted = count(gaps + 1, k, k, mod) - count(gaps + 1, k - 1, k, mod)
    return ((c + 1) * comb(n, c + 1) - ordinary - (c - 1) * shifted) % mod


if __name__ == "__main__":
    print(wins(1000000, 100, 1000036000099))
