import numpy as np


def mobius(n):
    prime = np.ones(n+1, dtype=bool)
    prime[:2] = False
    for p in range(2, int(n**0.5)+1):
        if prime[p]:
            prime[p*p::p] = False
    # A large prime with no other factors is handled in one assignment.
    mu = np.ones(n+1, dtype=np.int8)
    mu[0] = 0
    for p in np.flatnonzero(prime[:n//2+1]):
        mu[p::p] *= -1
        if p*p <= n:
            mu[p*p::p*p] = 0
    mu[prime] = -1
    return mu


def inversions(prefix):
    # Inversions of the stable sorting permutation. Append fixed points
    # so that every interval splits into two equally sized halves.
    n = len(prefix)
    size = 1 << (n-1).bit_length()
    order = np.arange(size, dtype=np.int32)
    order[:n] = prefix.argsort(kind="stable")
    total = 0
    half = size//2
    while half:
        right = (order & half) != 0
        # Each left index contributes the number of preceding right indices
        # in its block. Sum positions and subtract their sorted positions.
        pos = np.flatnonzero(~right)
        total += int(pos.sum()) - size//2*(size-half-1)//2
        if half > 1:
            order = np.concatenate((order[pos], order[right]))
        half //= 2
    return total


def solve(n):
    mu = mobius(n)
    total = n*(n+1)//2
    for sign in (1, -1):
        steps = np.array([0, 100, -99], dtype=np.int8)[mu*sign]
        total -= inversions(steps.cumsum(dtype=np.int32))
    return total


if __name__ == "__main__":
    print(solve(20_000_000))
