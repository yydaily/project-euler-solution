from math import isqrt

import numpy as np
from numba import njit

MOD = 10**9+7


@njit
def count(n, target, moves, vertical):
    # Only store points (i,j) with i >= j.
    dp = np.empty((n+1)*(n+2)//2, np.int32)
    row = np.empty(n+1, np.int64)
    for i in range(n+1):
        row[:i+1] = 0
        if i == 0:
            row[0] = 1
        for dx, dy in moves:
            if dx > i or dy > i:
                continue
            x = i-dx
            base = x*(x+1)//2
            end = min(i-dy, x)
            for y in range(end+1):
                row[y+dy] += dp[base+y]
            for y in range(end+1, min(i-dy+1, i)):
                row[y+dy] += dp[y*(y+1)//2+x]
        base = i*(i+1)//2
        for j in range(i+1):
            v = row[j]
            for step in vertical:
                if step > j:
                    break
                v += (2 if i == j else 1)*dp[base+j-step]
            dp[base+j] = v % MOD
    return dp[n*(n+1)//2+target]


def solve(w, h):
    n = max(w, h)
    a, b = 1, 2
    moves, vertical = [], []
    while a*a <= 2*n*n:
        if a <= n:
            vertical.append(a)
        for dx in range(1, min(n, a)+1):
            dy = isqrt(a*a-dx*dx)
            if dy <= n and dy*dy+dx*dx == a*a:
                moves.append((dx, dy))
        a, b = b, a+b
    return count(n, min(w, h), np.array(moves), np.array(vertical))


if __name__ == "__main__":
    print(solve(10000, 10000))
