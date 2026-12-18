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
    base = bytearray(b"\x01") * (bound + 1)
    interval = bytearray(b"\x01") * (high - low)
    for p in range(2, bound + 1):
        if not base[p]:
            continue
        if p * p <= bound:
            base[p*p::p] = bytes((bound - p*p) // p + 1)
        start = max(p * p, (low + p - 1) // p * p)
        if start < high:
            interval[start-low::p] = bytes((high - 1 - start) // p + 1)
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
