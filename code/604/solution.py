import numpy as np
from numba import njit


@njit
def solve(n):
    limit = 2_200_000
    phi = np.arange(limit+1, dtype=np.int32)
    for p in range(2, limit+1):
        if phi[p] == p:
            for j in range(p, limit+1, p):
                phi[j] -= phi[j]//p

    budget = 2*n
    points = 1
    for s in range(2, limit+1):
        if s*phi[s] > budget:
            extra, slack = divmod(budget, s)
            # An unpaired step can use a balanced vector of odd sum.
            assert extra % 2 == 0 or s % 2 or slack >= 2
            return points + extra
        points += phi[s]
        budget -= s*phi[s]
    raise ValueError("increase sieve limit")


if __name__ == "__main__":
    print(solve(10**18))
