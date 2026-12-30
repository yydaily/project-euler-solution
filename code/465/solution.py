from math import isqrt
import numpy as np

MOD = 1_000_000_007


def solve(n):
    bound = min(n, 5_000_000)
    small = np.arange(bound+1, dtype=np.int64)
    for p in range(2, bound+1):
        if small[p] == p:
            small[p::p] -= small[p::p] // p
    # Only the hyperbola split needs individual totients, up to sqrt(n).
    phi = small[:isqrt(n)+1].copy()
    small.cumsum(out=small)
    large = [0]*(n//(bound+1)+1)
    indices = np.arange(1, isqrt(n)+1, dtype=np.int64)

    # Hyperbola split of sum(phi(i) * floor(x/i)) = x*(x+1)/2.
    for i in range(len(large)-1, 0, -1):
        x = n//i
        s = isqrt(x)
        cut = x//(bound+1)
        q = x//indices[:s]
        total = x*(x+1)//2 - int(phi[1:s+1] @ (q-s))
        total -= int(small[q[max(1, cut):]].sum())
        large[i] = total - sum(large[i*d] for d in range(2, cut+1))

    product, singles, opposite = 1, 0, 0
    left, previous = 1, 0
    while left <= n:
        r = n//left
        right = n//r
        current = int(small[right]) if right <= bound else large[r]
        pairs = 4*(current-previous)
        product = product*pow(r+1, pairs, MOD) % MOD
        singles += pairs*r
        opposite += pairs*r*r
        previous, left = current, right+1
    return (product*product-1-2*singles*product+opposite) % MOD


if __name__ == "__main__":
    print(solve(7**13))
