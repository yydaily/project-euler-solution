from itertools import compress
from math import isqrt

MOD = 10**9 + 7


def solve(k):
    total = 2 << (k.bit_length()-1)
    root = isqrt(k)
    base = bytearray((root+1)//2)
    primes = []
    for p in range(3, root+1, 2):
        if base[p//2]:
            continue
        primes.append(p)
        for j in range(p*p//2, len(base), p):
            base[j] = 1
        power = p
        while power*p <= k:
            power *= p
        total = total*power % MOD

    # Each surviving odd number above sqrt(k) contributes exactly once.
    stop = (k+1)//2
    block = max(root, 1 << 16)
    for lo in range(len(base), stop, block):
        hi = min(stop, lo+block)
        keep = bytearray([1])*(hi-lo)
        for p in primes:
            if p*p//2 >= hi:
                break
            first = max(p*p//2-lo, (p//2-lo) % p)
            keep[first::p] = bytes((hi-lo-first+p-1)//p)
        for p in compress(range(2*lo+1, 2*hi, 2), keep):
            total = total*p % MOD
    return total


if __name__ == "__main__":
    print(solve(10**8))
