import numpy as np
from numba import njit

MOD = 1_020_202_009


@njit
def coefficient(n, inv_fact):
    # Solve cos(x) F(x) = 1 + sin(x) for one parity of coefficients.
    coeff = np.zeros(n//2+1, np.int64)
    coeff[0] = 1
    for i in range(1, len(coeff)):
        value = 0
        if n % 2:
            value = inv_fact[2*i+1] * (-1 if i % 2 else 1)
        # Eight pairs fit in a signed 64-bit accumulator.
        for j in range(1, i, 2):
            value += inv_fact[2*j]*coeff[i-j] - inv_fact[2*j+2]*coeff[i-j-1]
            if j % 16 == 15:
                value %= MOD
        if i % 2:
            value += inv_fact[2*i]
        coeff[i] = value % MOD
    return coeff[-1]


def solve(n):
    fact = 1
    for i in range(2, n+1):
        fact = fact*i % MOD
    inv_fact = np.empty(n+1, np.int64)
    inv_fact[n] = pow(fact, -1, MOD)
    for i in range(n, 0, -1):
        inv_fact[i-1] = inv_fact[i]*i % MOD
    return fact*coefficient(n, inv_fact) % MOD


if __name__ == "__main__":
    print(solve(24680))
