MOD = 14**8


def phi(n):
    result = n
    for p in (2, 3, 7):
        if n % p == 0:
            result -= result // p
    return result


def tower(height, mod):
    if mod == 1:
        return 0
    if height <= 3:
        return (1, 2, 4, 16)[height] % mod
    period = phi(mod)
    # The true exponent and its lifted residue both kill the 2-part.
    return pow(2, tower(height - 1, period) + period, mod)


def solve():
    height, m = 3, MOD
    while m > 1:
        height += 1
        m = phi(m)
    stable = tower(height, MOD)
    return (1 + 3 + 7 + 61 + tower(7, MOD) + 2 * stable - 9) % MOD


if __name__ == "__main__":
    print(solve())
