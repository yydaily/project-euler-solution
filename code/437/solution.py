from math import isqrt
import numpy as np


def both_one(p, exponent):
    # The two roots both have this power equal to 1 iff X^exponent
    # reduces to 1 modulo X^2-X-1 over the field of p elements.
    a = np.zeros_like(p)
    b = np.ones_like(p)
    for bit in reversed(range(int(exponent.max(initial=0)).bit_length())):
        c = a * (2*b - a) % p
        d = (a*a + b*b) % p
        odd = (exponent >> bit) & 1
        a = np.where(odd, d, c)
        b = np.where(odd, (c+d) % p, d)
    return (a == 0) & (b == 1)


def solve(limit):
    # Index i represents the odd integer 2*i+1.
    sieve = np.ones(limit // 2, dtype=bool)
    sieve[0] = False
    for p in range(3, isqrt(limit-1)+1, 2):
        if sieve[p//2]:
            sieve[p*p//2::p] = False
    # Each composite half-order gets a small prime factor.
    factor = np.zeros(len(sieve), dtype=np.uint16)
    for p in range(isqrt(len(sieve)), 2, -1):
        if p % 2 and sieve[p//2]:
            factor[p*p::p] = p
    count, total = (1, 5) if limit > 5 else (0, 0)
    for start in range(0, len(sieve), 2_000_000):
        p = 2*(start + np.flatnonzero(sieve[start:start+2_000_000])) + 1
        p = p[(p % 5 == 1) | (p % 5 == 4)]
        # For p = 3 mod 4 exactly one root is a nonsquare.
        test = p % 4 == 1
        good = ~test
        good[test] = ~both_one(p[test], (p[test]-1)//2)
        p = p[good]
        rest = (p-1)//2
        rest //= rest & -rest
        while len(p):
            done = rest == 1
            count += int(done.sum())
            total += int(p[done].sum())
            p, rest = p[~done], rest[~done]
            q = factor[rest]
            q = np.where(q == 0, rest, q)
            keep = ~both_one(p, (p-1)//q)
            p, rest, q = p[keep], rest[keep], q[keep]
            rest //= q
            repeat = rest % q == 0
            while repeat.any():
                rest[repeat] //= q[repeat]
                repeat = rest % q == 0
    return count, total


if __name__ == "__main__":
    print(solve(10**8)[1])
