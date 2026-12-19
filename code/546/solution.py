MOD = 10**9 + 7


def count(k, n):
    poly = [1]
    degree = 0
    while n:
        n, digit = divmod(n, k)
        # Multiply by (1+z+...+z^(k-1))^(degree+2).
        for _ in range(degree+2):
            out = []
            window = 0
            for i in range(len(poly)+k-1):
                if i < len(poly):
                    window += poly[i]
                if i >= k:
                    window -= poly[i-k]
                out.append(window % MOD)
            poly = out
        poly = poly[digit::k]
        degree += 1
    return poly[0]


if __name__ == "__main__":
    print(sum(count(k, 10**14) for k in range(2, 11)) % MOD)
