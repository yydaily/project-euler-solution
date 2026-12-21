from numba import njit

MOD = 1234567891


@njit
def coefficients(m, half):
    prev, curr, falling, factorial = 0, 1, 1, 1
    for k in range(m):
        # curr = k! [x^k] (1-x+x^2)^half.
        nxt = ((k-half)*curr + k*(2*half-k+1) % MOD*prev) % MOD
        prev, curr = curr, nxt
        falling = falling*(2*half-k) % MOD
        factorial = factorial*(k+1) % MOD
    return falling, curr, factorial


def solve(m, n):
    if (m+n) % 2:
        return 0
    falling, curr, factorial = coefficients(min(m, n), (m+n)//2)
    return (falling+2*curr)*pow(3*factorial, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(123456789, 987654321))
