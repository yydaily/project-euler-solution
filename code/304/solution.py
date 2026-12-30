from math import isqrt

MOD = 1234567891011
BLOCK = 4000000


def fibonacci(n):
    a, b = 0, 1
    for bit in bin(n)[2:]:
        c = a * (2 * b - a) % MOD
        d = (a * a + b * b) % MOD
        a, b = (c, d) if bit == "0" else (d, (c + d) % MOD)
    return a, b


def sieve(low, high):
    bound = isqrt(high - 1)
    # The base sieve stores odd 2*i+1. Keep full offsets in the interval.
    size = (bound + 1) // 2
    base = bytearray(b"\x01") * size
    interval = bytearray(b"\x01") * (high - low)
    for n in range(low, min(2, high)):
        interval[n - low] = 0
    even = max(4, low + (low & 1))
    interval[even-low::2] = bytes(len(range(even, high, 2)))
    for p in range(3, bound + 1, 2):
        if not base[p // 2]:
            continue
        if p * p <= bound:
            k = p * p // 2
            base[k::p] = bytes(len(range(k, size, p)))
        start = max(p * p, (low + p - 1) // p * p)
        if start % 2 == 0:
            start += p
        if start < high:
            interval[start-low::2*p] = bytes(len(range(start, high, 2*p)))
    return interval


def solve(low, needed):
    a, b = fibonacci(low)
    total = 0
    while needed:
        for prime in sieve(low, low + BLOCK):
            if prime:
                total = (total + a) % MOD
                needed -= 1
                if not needed:
                    break
            a, b = b, (a + b) % MOD
        low += BLOCK
    return total


if __name__ == "__main__":
    print(solve(10**14 + 1, 100000))
