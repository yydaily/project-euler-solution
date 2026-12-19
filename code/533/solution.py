from math import log
import numpy as np
from numba import njit

MOD = 10**9


@njit
def solve(n):
    # Store m=2*i, the candidate exponent, at index i.
    limit = (n-1)//2
    composite = np.zeros(limit+1, dtype=np.bool_)
    score = np.zeros(limit+1)
    for i in range(1, limit+1):
        p = 2*i+1
        if composite[i]:
            continue
        if p*p <= n:
            composite[p*p//2::p] = True
        step = i
        weight = log(p)
        while step <= limit:
            for j in range(step, limit+1, step):
                score[j] += weight
            step *= p

    # The factor 8 is common. Add the remaining powers of two.
    step = 2
    while step <= limit:
        for j in range(step, limit+1, step):
            score[j] += log(2.0)
        step *= 2

    best = np.argmax(score)
    top = score[best]
    score[best] = 0
    assert top - np.max(score) > 1e-6
    result = 8
    t = best
    while t % 2 == 0:
        result = result*2 % MOD
        t //= 2
    for i in range(1, best+1):
        if best % i == 0 and not composite[i]:
            p = 2*i+1
            step = i
            while best % step == 0:
                result = result*p % MOD
                step *= p
    return (result+1) % MOD


if __name__ == "__main__":
    print(f"{solve(20000000):09d}")
