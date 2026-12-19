from array import array
from math import isqrt

MOD = 1_000_000_007


def odd_products(limit):
    # Remove 2 from odd squares plus one, where it occurs exactly once.
    rest = array('Q', ((i*i+1) >> (i & 1) for i in range(limit+1)))
    product = array('I', [1]) * (limit+1)
    prime = bytearray(b'\x01') * (limit+1)
    for p in range(2, isqrt(limit)+1):
        if prime[p]:
            prime[p*p::p] = bytes((limit-p*p)//p+1)

    for p in range(5, limit+1, 4):
        if not prime[p]:
            continue
        a = 2
        root = pow(a, (p-1)//4, p)
        while root == 1 or root == p-1:
            a += 1
            root = pow(a, (p-1)//4, p)
        for start in (root, p-root):
            for i in range(start, limit+1, p):
                value = rest[i] // p
                power = p
                while value % p == 0:
                    value //= p
                    power *= p
                rest[i] = value
                product[i] = product[i] * (1+power) % MOD

    for i, value in enumerate(rest):
        if value > 1:
            product[i] = product[i] * (1+value) % MOD
    return product


def solve(n):
    product = odd_products(n+1)
    total = sum(product[i-1]*product[i+1]*(1 if i % 2 else 5)
                for i in range(1, n+1))
    fourth = n*(n+1)*(2*n+1)*(3*n*n+3*n-1)//30
    return (total - fourth - 4*n) % MOD


if __name__ == "__main__":
    print(solve(10**7))
