import numpy as np
from numba import njit


@njit
def solve(n):
    limit = min(2_200_000, 2*n+2)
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
            # An odd number of steps with no slack needs an exact balance.
            # At sums 18 and 30 no three distinct paired offsets sum to zero.
            if extra % 2 and s % 2 == 0 and slack == 0:
                if s % 4 == 0 or extra == 1 or extra == phi[s]-1 or s == 18 or s == 30:
                    extra -= 1
            return points + extra
        points += phi[s]
        budget -= s*phi[s]
    raise ValueError("increase sieve limit")


if __name__ == "__main__":
    print(solve(10**18))
