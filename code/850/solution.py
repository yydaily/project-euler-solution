from math import isqrt

import numpy as np
from numba import njit

MOD = 2*977676779


@njit
def weighted(n, start, k, primes):
    total = n % MOD
    for i in range(start, len(primes)):
        p = primes[i]
        if p*p > n:
            break
        q = n//(p*p)
        e, prev = 2, 1
        while q:
            if (e-1) % k:
                h = prev*(p-1) % MOD
                prev = prev*p % MOD
                sub = q if q < p*p else weighted(q, i+1, k, primes)
                total = (total+h*(sub % MOD)) % MOD
            q //= p
            e += 1
    return total


@njit
def difference(n, start, k, end, primes):
    # h_k and h_end agree until a prime exponent exceeds k.
    total = 0
    for i in range(start, len(primes)):
        p = primes[i]
        test = n
        for _ in range(k+1):
            test //= p
            if test == 0:
                return total
        q = n//(p*p)
        e, common, local = 2, 1, 1
        while q:
            high = common*(p-1) % MOD
            common = common*p % MOD
            if e <= k:
                local = common
                if q >= p*p:
                    total += high*difference(q, i+1, k, end, primes) % MOD
            else:
                full = q if q < p*p else weighted(q, i+1, end, primes)
                total -= high*(full % MOD) % MOD
                if (e-1) % k:
                    low = local*(p-1) % MOD
                    local = local*p % MOD
                    sub = q if q < p*p else weighted(q, i+1, k, primes)
                    total += low*(sub % MOD) % MOD
            total %= MOD
            q //= p
            e += 1
    return total


def solve(n):
    limit = isqrt(n)
    sieve = np.ones(limit+1, dtype=np.bool_)
    sieve[:2] = False
    for p in range(2, isqrt(limit)+1):
        if sieve[p]:
            sieve[p*p::p] = False
    primes = np.flatnonzero(sieve)
    end = (n.bit_length()-1) | 1
    count = (n+1)//2
    doubled = count*n*(n+1)//2
    doubled -= n
    if count > 1:
        doubled -= (count-1)*weighted(n, 0, end, primes)
        for k in range(3, end, 2):
            doubled -= difference(n, 0, k, end, primes)
    return (doubled % MOD)//2


if __name__ == "__main__":
    print(solve(33557799775533))
