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
def paths(a, b, k):
    num = den = 1
    lo, hi = 1, power(k, a)
    for i in range(1, b+1):
        if k == 1:
            num = num*(a+i) % MOD
            den = den*i % MOD
        else:
            lo = lo*k % MOD
            hi = hi*k % MOD
            num = num*(hi-1) % MOD
            den = den*(lo-1) % MOD
    assert den != 0
    return num*power(den, MOD-2) % MOD


if __name__ == "__main__":
    print(sum(paths(10**k+k, 10**k+k, k) for k in range(1, 8)) % MOD)
