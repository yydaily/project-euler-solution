MOD = 10**9 + 7


def solve(m, w):
    size = 1 << (w - 3).bit_length()
    radius = w - 3
    total = w * (w - 1) * (w - 2) // 6
    zero_xor = 0
    for mask in range(size):
        signs = [(-1) ** bin(mask & g).count("1") for g in range(size)]
        poly = [sum(signs[g] * ((w - 1 - g - abs(d)) // 2)
                    for g in range(w - 2 - abs(d)))
                for d in range(-radius, radius + 1)]
        dp = [1]
        for _ in range(m):
            nxt = [0] * (len(dp) + 2 * radius)
            for j, c in enumerate(poly):
                if c:
                    for i, x in enumerate(dp):
                        nxt[i+j] += c * x
            dp = [x % MOD for x in nxt]
        if mask == 0:
            ties = dp[m * radius]
        zero_xor += dp[m * radius]
    return ((pow(total, m, MOD) + ties) * pow(2, -1, MOD)
            - zero_xor * pow(size, -1, MOD)) % MOD


if __name__ == "__main__":
    print(solve(8, 64))
