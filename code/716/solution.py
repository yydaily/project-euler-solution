MOD = 1_000_000_007


def stats(n):
    x = pow(2, n, MOD)
    return (x - n - 1, x - 2 * n, n * x - 2 * (x - 1),
            n * (x + 2) - 4 * (x - 1))


def solve(h, w):
    p, q, a, b = stats(h)
    u, v, c, d = stats(w)
    nodes = h * w * pow(2, h + w, MOD)
    covered = 2 * a * c - b * d
    components = 2 * p * u - q * v
    return (nodes - covered + components) % MOD


if __name__ == "__main__":
    print(solve(10_000, 20_000))
