from numba import njit

MOD = 135707531


@njit
def power(x, exponent):
    value = 1
    while exponent:
        if exponent & 1:
            value = value*x % MOD
        x = x*x % MOD
        exponent >>= 1
    return value


@njit
def solve(n):
    # Keep one fraction for all cycle lengths, starting with the zero-indegree term.
    num = n*(n-1) % MOD * power(n-2, n-1) % MOD
    den, falling = 1, n
    for k in range(2, n-1):
        falling = falling * (n-k+1) % MOD
        term = falling * power(n-k-1, n-k) % MOD
        num = (num*k + den*term) % MOD
        den = den*k % MOD
    return num * power(den, MOD-2) % MOD


if __name__ == "__main__":
    print(solve(12344321))
