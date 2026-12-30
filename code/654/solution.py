import numpy as np
from numba import njit

MOD = 10**9+7


@njit
def section(a, b, odd, symmetric=False):
    # Keep only coefficients of the specified parity.
    n = len(a)
    out = np.zeros(n, np.int64)
    for i in range(n):
        target = 2*i+odd
        total = 0
        end = i if symmetric else min(n, target+1)
        for j in range(max(0, target-n+1), end):
            total += a[j]*b[target-j]
            if j % 8 == 7:
                total %= MOD
        if symmetric:
            # For Q(z) Q(-z), off-diagonal terms at degree 2*i occur in pairs.
            total = 2*(total % MOD) + a[i]*b[i]
        out[i] = total % MOD
    return out


@njit
def solve(n, m):
    d = n-1
    prev = np.zeros(n, np.int64)
    prev[0] = 1
    curr = prev.copy()
    curr[1] = MOD-1
    if d % 2 == 0:
        curr[2] = MOD-1
    for degree in range(3 if d % 2 else 4, d+1, 2):
        for i in range(degree+1):
            shifted = curr[i-2] if i >= 2 else 0
            prev[i] = (2*curr[i]-shifted-prev[i]) % MOD
        prev, curr = curr, prev

    k = m+1
    while k:
        if k < len(curr)-1:
            prev = prev[:k+1]
            curr = curr[:k+1]
        neg = curr.copy()
        for i in range(1, len(curr), 2):
            neg[i] = -neg[i]
        prev = section(prev, neg, k % 2)
        curr = section(curr, neg, 0, True)
        k //= 2
    return prev[0]


if __name__ == "__main__":
    print(solve(5000, 10**12))
