import numpy as np
from numba import njit


@njit
def subtotal(n, x, need, start, primes, cost, small, large, count):
    total = need
    last = primes[start-1]
    if x <= last:
        return total
    root = int(x**0.5)
    # A prime above sqrt(x) is necessarily the final factor.
    low = max(last, root)
    mid = min(x, max(low, need))
    sx = small[x] if x < len(small) else large[n//x]
    total += sx - small[mid] + need*(count[mid]-count[low])
    i = start
    while i < len(primes) and primes[i] <= root:
        p = primes[i]
        q, e = x//p, 1
        while q > 0:
            total += subtotal(n, q, max(need, cost[p, e]), i+1, primes, cost, small, large, count)
            q //= p
            e += 1
        i += 1
    return total


@njit
def solve(n):
    if n < 2:
        return 0
    root = int(n**0.5)
    cost = np.zeros((root+1, 28), dtype=np.int32)
    primes = np.ones(root+1, dtype=np.int64)
    small = np.zeros(root+1, dtype=np.int64)
    large = np.zeros_like(small)
    count = np.zeros_like(small)
    for i in range(1, root+1):
        x = n//i
        small[i] = i*(i+1)//2-1
        large[i] = x*(x+1)//2-1
    size = 1
    for p in range(2, root+1):
        count[p] = count[p-1]
        if small[p] == small[p-1]:
            continue
        primes[size] = p
        size += 1
        count[p] += 1
        # Sieve prime sums at all small arguments and all quotients n/i.
        base = small[p-1]
        for i in range(1, min(root, n//(p*p))+1):
            j = i*p
            s = large[j] if j <= root else small[n//j]
            large[i] -= p*(s-base)
        for i in range(root, p*p-1, -1):
            small[i] -= p*(small[i//p]-base)

        # At m = j*p the exponent in m! rises by 1+v_p(j).
        power, j, e = 1, 0, 0
        while power <= n//p:
            j += 1
            t = j
            while power <= n//p:
                power *= p
                e += 1
                cost[p, e] = j*p
                if t % p:
                    break
                t //= p
    return subtotal(n, n, 0, 1, primes[:size], cost, small, large, count)


if __name__ == "__main__":
    print(solve(10**8))
