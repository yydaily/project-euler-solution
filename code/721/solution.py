from numba import njit

MOD = 999_999_937


@njit
def solve(limit):
    total = 0
    c = 1
    bit = 1
    for a in range(1, limit + 1):
        if c * c < a:
            c += 1
        exponent = a * a
        while 2 * bit <= exponent:
            bit *= 2
        x, y = c, 1
        mask = bit // 2
        while mask:
            x, y = (x*x + (a*y % MOD)*y) % MOD, 2*x*y % MOD
            if exponent & mask:
                x, y = (c*x + a*y) % MOD, (x + c*y) % MOD
            mask //= 2
        total += 2 * x - int(c*c != a)
    return total % MOD


if __name__ == "__main__":
    print(solve(5_000_000))
