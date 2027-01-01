import numpy as np
from numba import njit


@njit
def hits(q, p):
    x = anchor = 1
    span = 1
    while True:
        for _ in range(span):
            if p == 2:
                x = (x*x + 1) % q
            else:
                base, power, y = x, p, 1
                while power:
                    if power & 1:
                        y = y*base % q
                    base = base*base % q
                    power >>= 1
                x = (y + 1) % q
            if x == 0:
                return True
            if x == anchor:
                return False
        anchor = x
        span *= 2


@njit
def solve(limit):
    composite = np.zeros(limit // 2 + 1, dtype=np.bool_)
    primes = []
    products = [1]
    for q in range(2, limit + 1):
        if q > 2 and (q % 2 == 0 or composite[q // 2]):
            continue
        if q > 2 and q*q <= limit:
            primes.append(q)
            for i in range(q*q, limit + 1, 2*q):
                composite[i // 2] = True
        if q > 2 and (q % 4 != 1 or not hits(q, 2)):
            continue
        n = q - 1
        while n % 2 == 0:
            n //= 2
        for p in primes:
            if p*p > n:
                break
            if n % p != 0:
                continue
            if not hits(q, p):
                n = 0
                break
            while n % p == 0:
                n //= p
        if n == 0 or (n > 1 and not hits(q, n)):
            continue
        if q*q <= limit:
            assert not hits(q*q, 2)
        for i in range(len(products)):
            if products[i] <= limit // q:
                products.append(products[i] * q)
    return sum(products)


if __name__ == "__main__":
    print(solve(10000000))
