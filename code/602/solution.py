from numba import njit

MOD = 10**9 + 7


@njit
def mod_power(base, exponent):
    result = 1
    while exponent:
        if exponent & 1:
            result = result*base % MOD
        base = base*base % MOD
        exponent >>= 1
    return result


@njit
def coefficient(n, k):
    if k == 0:
        return 0
    total = mod_power(k, n)
    falling = factorial = 1
    for j in range(1, k):
        # Keep the partial sum multiplied by j!, clearing all denominators.
        falling = (MOD-falling)*(n+2-j) % MOD
        factorial = factorial*j % MOD
        total = (total*j + falling*mod_power(k-j, n)) % MOD
    return total*mod_power(factorial, MOD-2) % MOD


if __name__ == "__main__":
    print(coefficient(10**7, 4*10**6))
