MOD = 10**9


def length(n):
    # t is the current base plus one.
    t = 3 + (n & 1)
    if n & 2:
        t *= 2
    if n & 4:
        t *= 2**t
    if n & 8:
        for i in range(t):
            exponent = t if i == 0 else t + MOD
            following = t * pow(2, exponent, MOD) % MOD
            if i and following == t:
                break
            t = following
    return (t - 3) % MOD


if __name__ == "__main__":
    print(sum(map(length, range(1, 16))) % MOD)
