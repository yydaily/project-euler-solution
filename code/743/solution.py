from numba import njit

MOD = 1_000_000_007


@njit
def scaled(k, term, ratio):
    total, fact = term, 1
    for i in range(1, k // 2 + 1):
        j = k - 2*i + 1
        term = term * (j*(j+1) % MOD) % MOD * ratio % MOD
        total = (total * (i*i % MOD) + term) % MOD
        fact = fact * i % MOD
    return total, fact


def solve(k, n):
    total, fact = scaled(k, pow(2, n, MOD), pow(2, -2*(n//k), MOD))
    return total * pow(fact, -2, MOD) % MOD


if __name__ == "__main__":
    print(solve(10**8, 10**16))
