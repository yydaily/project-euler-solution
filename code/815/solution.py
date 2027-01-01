import numpy as np
from numba import njit


@njit
def solve(n):
    dp = np.zeros((n+1, n+1, n+1))
    mean = 0.0
    for target in range(1, n+1):
        # a unseen values, b singles, c pairs, d triples.
        for a in range(1, n+1):
            # Only states with active < target <= active+a need evaluation.
            upper = min(n-a, target-1)
            for b in range(upper+1):
                for c in range(upper-b+1):
                    first = max(0, target-a-b-c)
                    for d in range(first, upper-b-c+1):
                        hit = b+c+d+1 == target
                        v = 4*a*(1.0 if hit else dp[b+1, c, d])
                        if b:
                            v += 3*b*dp[b-1, c+1, d]
                        if c:
                            v += 2*c*dp[b, c-1, d+1]
                        if d > first:
                            v += d*dp[b, c, d-1]
                        dp[b, c, d] = v/(4*a+3*b+2*c+d)
        mean += dp[0, 0, 0]
    return mean


if __name__ == "__main__":
    print(f"{solve(60):.8f}")
