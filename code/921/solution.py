MOD = 398874989
ROOT = 326226736
WIDTH = 20000


def powers(base):
    lo, hi = [1], [1]
    step = pow(base, WIDTH, MOD)
    for _ in range(1, WIDTH):
        lo.append(lo[-1] * base % MOD)
        hi.append(hi[-1] * step % MOD)
    return lambda e: hi[e // WIDTH] * lo[e % WIDTH] % MOD


def solve(m):
    pos, neg = powers(ROOT + 2), powers(ROOT - 2)
    inv = pow(2 * ROOT, -1, MOD)
    prev = e = 5
    total = 0
    for _ in range(2, m + 1):
        x, y = pos(e), neg(e)
        p = (x + y) * inv % MOD
        q = (x - y) * ((MOD + 1) // 2) % MOD
        total += pow(p, 5, MOD) + pow(q, 5, MOD)
        prev, e = e, prev * e % (MOD - 1)
    return total % MOD


if __name__ == "__main__":
    print(solve(1618034))
