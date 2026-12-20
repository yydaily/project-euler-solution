from numba import njit

MOD = 1_000_000_033


@njit
def fraction(n):
    count = total = 0
    numerator = paths = hooks = odd = power = 1
    for layer in range(1, n + 1):
        power = 2 * power % MOD
        paths = paths * (power - 1) % MOD
        odd = odd * (2 * layer - 1) % MOD
        numerator = numerator * paths % MOD
        for _ in range(layer):
            count += 1
            numerator = numerator * count % MOD
        hooks = hooks * odd % MOD
        total = (total * odd + numerator) % MOD
    return total, hooks


def solve(n):
    total, hooks = fraction(n)
    return total * pow(hooks, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(10_000))
