from functools import lru_cache

MOD = 998244353
ANY = -1


def accepts(v, x):
    return v == ANY or (x & v) != 0


def reduce_mask(v, bit):
    return ANY if v == ANY or (v & bit) else v >> 1


def solve(n, bound):
    # Number of parity strings with fixed ends and no consecutive ones.
    patterns = [[1, 0, 0, 1]]
    for _ in range(1, n):
        a, b, c, d = patterns[-1]
        patterns.append([(a+b) % MOD, a, (c+d) % MOD, c])

    @lru_cache(None)
    def dp(length, top, left, right):
        if left == 0 or right == 0:
            return 0
        if top == 0:
            return int(length == 1 and left == right == ANY)
        if top % 2 == 0:
            total = dp(length, top-1, left, right)
            for i in range(length):
                a = dp(i, top-1, left, top) if i else accepts(left, top)
                j = length-1-i
                b = dp(j, top, top, right) if j else accepts(right, top)
                total += a*b
        else:
            total = stable(length, top, left, right)
            for i in range(1, length):
                total += stable(i, top, left, 1)*dp(length-i, top, 1, right)
        return total % MOD

    @lru_cache(None)
    def stable(length, top, left, right):
        total = 0
        for pair, ways in enumerate(patterns[length-1]):
            a = reduce_mask(left, pair >> 1)
            b = reduce_mask(right, pair & 1)
            total += ways*dp(length, top//2, a, b)
        return total % MOD

    return dp(n, bound, ANY, ANY)


if __name__ == "__main__":
    print(solve(123, 123456789))
