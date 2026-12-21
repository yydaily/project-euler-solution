import numpy as np
from numba import njit

MOD = 1_000_000_007


@njit
def power(x, e):
    result = 1
    while e:
        if e & 1:
            result = result * x % MOD
        x = x * x % MOD
        e //= 2
    return result


@njit
def solve(n):
    mu = np.full(n + 1, 2, dtype=np.int8)  # 2 means unvisited
    mu[1] = 1
    for p in range(2, n + 1):
        if mu[p] == 2:
            for j in range(p, n + 1, p):
                mu[j] = -1 if mu[j] == 2 else -mu[j]
            if p*p <= n:
                for j in range(p*p, n + 1, p*p):
                    mu[j] = 0

    top = bottom = factorial = h = 1
    k = 1
    right = n
    while right:
        q = n // right
        left = n // (q+1)
        pos = neg = 1
        balance = 0
        for d in range(left+1, right+1):
            if mu[d] == 1:
                pos = pos * d % MOD
                balance += 1
            elif mu[d] == -1:
                neg = neg * d % MOD
                balance -= 1
        while k < q:
            factorial = factorial * k % MOD
            h = h * factorial % MOD
            k += 1
        e = q * (q-1) // 2
        top = top * power(pos, e) % MOD
        bottom = bottom * power(neg, e) % MOD
        if balance > 0:
            top = top * power(h, balance) % MOD
        elif balance < 0:
            bottom = bottom * power(h, -balance) % MOD
        right = left
    return top * power(bottom, MOD-2) % MOD


if __name__ == "__main__":
    print(solve(10**8))
