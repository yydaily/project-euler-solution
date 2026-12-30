from numba import njit

MOD = 10**9+7


@njit
def power(a, e):
    r = 1
    while e:
        if e & 1:
            r = r*a % MOD
        a = a*a % MOD
        e //= 2
    return r


@njit
def solve(k, n):
    if k == 1:
        return 1
    exponent = (n+1) % (MOD-1)
    # Factor out (-1)^(k+1), then scale the j-th partial sum by j! (j-1)!.
    total = (1-k*((n+1) % MOD)) % MOD
    den, weight = 1, k*(k-1) % MOD
    for j in range(2, k):
        ratio = j*(j-1) % MOD
        total = (total*ratio + weight*(power(j, exponent)-1)) % MOD
        den = den*ratio % MOD
        weight = (MOD-weight)*(k-j) % MOD*(j-1) % MOD
    if k % 2 == 0:
        total = -total
    return total * power(den, MOD-2) % MOD


if __name__ == "__main__":
    print(solve(10**7, 10**12))
