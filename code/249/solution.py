from math import isqrt
from operator import add

MOD = 10**16
BLOCK = 8192


def sieve(n):
    prime = bytearray([1]) * (n + 1)
    prime[:2] = b'\0\0'
    for p in range(2, isqrt(n) + 1):
        if prime[p]:
            prime[p * p::p] = bytes((n - p * p) // p + 1)
    return prime


def solve(limit):
    primes = [i for i, flag in enumerate(sieve(limit - 1)) if flag]
    total = sum(primes)
    ways = [0] * (total // 2 + 1)
    ways[0] = 1
    used = 0
    for step, p in enumerate(primes, 1):
        half = (used + p) // 2
        # Restore the old coefficients needed beyond the previous midpoint.
        for s in range(used // 2 + 1, half + 1):
            ways[s] = ways[used - s] if s <= used else 0
        # Snapshot both sources, then replace the entire block at once.
        for end in range(half + 1, p, -BLOCK):
            start = max(p, end - BLOCK)
            ways[start:end] = map(add, ways[start:end], ways[start - p:end - p])
        # Every step can at most double the largest count.
        if step % 32 == 0:
            for start in range(0, half + 1, BLOCK):
                end = min(half + 1, start + BLOCK)
                ways[start:end] = [value % MOD for value in ways[start:end]]
        used += p
    prime = sieve(total)
    return sum(ways[min(s, total - s)] for s in range(2, total + 1) if prime[s]) % MOD


if __name__ == "__main__":
    print(f"{solve(5000):016d}")
