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
    limit = n // 2
    # mu[i] corresponds to 2*i+1.
    mu = np.full((limit+1)//2 + 1, 2, dtype=np.int8)  # 2 means unvisited
    mu[0] = 1
    for p in range(3, limit + 1, 2):
        if mu[p//2] == 2:
            for j in range(p, limit + 1, 2*p):
                mu[j//2] = -1 if mu[j//2] == 2 else -mu[j//2]
            if p*p <= limit:
                for j in range(p*p, limit + 1, 2*p*p):
                    mu[j//2] = 0

    top = bottom = factorial = h = 1
    k = 1
    right = limit
    while right:
        q = n // right
        left = n // (q+1)
        pos = neg = 1
        balance = 0
        for d in range(left+1, right+1):
            sign = mu[d//2] if d % 2 else (-mu[d//4] if d % 4 == 2 else 0)
            if sign == 1:
                pos = pos * d % MOD
                balance += 1
            elif sign == -1:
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
