from math import fsum, log
from numba import njit

MOD = 409120391


@njit
def divisors(n):
    out = [1]
    while n % 2 == 0:
        n //= 2
    p = 3
    while n > 1:
        if p*p > n:
            p = n
        size = len(out)
        power = 1
        while n % p == 0:
            n //= p
            power *= p
            for i in range(size):
                out.append(out[i]*power)
        p += 2
    return out


def primes(residue):
    return [p for p in range(3, 500, 2)
            if p % 4 == residue and all(p % d for d in range(2, int(p**0.5)+1))]


def partitions(n, bound, factors):
    if n == 1:
        yield ()
        return
    for d in factors:
        if 1 < d <= bound and n % d == 0:
            for tail in partitions(n//d, d, factors):
                yield (d//2,) + tail


def minimum(target):
    one, three = primes(1), primes(3)
    best = None
    s = target+1
    div = divisors(s)
    for a in div:
        b = 2*(s//a)-1
        choices = divisors(b)
        for left in partitions(a, a, div):
            for right in partitions(b, b, choices):
                for even in range(1+bool(right)):
                    candidate = dict(zip(one, left))
                    candidate.update(zip(three, right[even:]))
                    if even:
                        candidate[2] = right[0]+1
                    if best is not None:
                        delta = [((candidate.get(p, 0)-best.get(p, 0))*log(p))
                                 for p in candidate.keys() | best.keys()]
                        if fsum(delta) >= 0:
                            continue
                    best = candidate
    return best


def solve():
    total = 0
    for k in range(1, 19):
        value = 1
        for p, e in minimum(10**k).items():
            value = value*pow(p, e, MOD) % MOD
        total += value
    return total % MOD


if __name__ == "__main__":
    print(solve())
