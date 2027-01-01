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
        for t in range((m+1)//2):
            if t == m//2:
                left = dp
            nxt = [0] * (len(dp) + 2 * radius)
            for j, c in enumerate(poly):
                if c:
                    for i, x in enumerate(dp):
                        nxt[i+j] += c * x
            dp = [x % MOD for x in nxt]
        # Align the two symmetric powers at their centers.
        if m % 2 == 0:
            left = dp
        offset = (m % 2)*radius
        center = sum(x*dp[i+offset] for i, x in enumerate(left)) % MOD
        if mask == 0:
            ties = center
        zero_xor += center
    return ((pow(total, m, MOD) + ties) * pow(2, -1, MOD)
            - zero_xor * pow(size, -1, MOD)) % MOD


if __name__ == "__main__":
    print(solve(8, 64))
