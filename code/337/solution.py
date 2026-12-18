from array import array
from math import isqrt

import numpy as np

MOD = 10**8


def totients(n):
    prime = bytearray(b"\x01") * (n + 1)
    for p in range(2, isqrt(n) + 1):
        if prime[p]:
            prime[p*p::p] = bytes(n // p - p + 1)
    phi = np.arange(n + 1, dtype=np.int32)
    # For primes above n/32, batch the updates by multiplier.
    split = max(2, n // 32)
    for p in range(2, split + 1):
        if prime[p]:
            phi[p::p] -= phi[p::p] // p
    large = np.flatnonzero(np.frombuffer(prime, dtype=np.uint8)[split + 1:]) + split + 1
    for k in range(1, n // (split + 1) + 1):
        ps = large[:large.searchsorted(n // k, side="right")]
        phi[k * ps] -= phi[k * ps] // ps
    return memoryview(phi)


def solve(n):
    phi = totients(n)
    prefix = array('I', [0]) * (n + 1)
    prefix[6] = 1
    # Totient values repeat often. Compress them in increasing order.
    rank = np.zeros(n + 1, dtype=np.int32)
    rank[phi[6:]] = 1
    rank.cumsum(dtype=np.int32, out=rank)
    size = int(rank[-1])
    rank = memoryview(rank)
    tree = array('q', [0]) * (size + 1)
    k = 1
    while k <= size:
        tree[k] = 1
        k *= 2
    total = 1
    for i in range(7, n + 1):
        v = phi[i]
        # Count endings with smaller totient, excluding all indices <= v.
        ways = -prefix[v]
        pos = rank[v]
        k = pos - 1
        while k:
            ways += tree[k]
            k &= k - 1
        ways %= MOD
        total = (total + ways) % MOD
        prefix[i] = total
        k = pos
        while k <= size:
            tree[k] += ways
            k += k & -k
    return total


if __name__ == "__main__":
    print(solve(20000000))
