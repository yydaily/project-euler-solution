from array import array
from math import gcd, isqrt

MOD = 1_000_000_007


def solve(n):
    bound = isqrt(n)
    factor = array("H", [0]) * (n+1)
    for p in range(2, bound+1):
        if not factor[p]:
            factor[p*p::p] = array("H", [p]) * ((n-p*p)//p+1)

    powers = array("I", [1]) * (bound+1)
    inverse = array("I", [0]) * (n+2)
    total, product = 0, 1
    for k in range(1, n//2 + 1):
        common = gcd(n+1, k)
        for value, multiply in (((n+1-k)//common, True), (k//common, False)):
            while value > 1:
                p = factor[value] or value
                if p > bound:
                    # Then value == p and the binomial exponent is either 0 or 1.
                    old, new = (1, p) if multiply else (p, 1)
                    value = 1
                else:
                    old = new = powers[p]
                    while value % p == 0:
                        value //= p
                        new = new*p if multiply else new//p
                    powers[p] = new
                if old > 1:
                    if not inverse[old+1]:
                        inverse[old+1] = pow(old+1, -1, MOD)
                    product = product * inverse[old+1] % MOD
                if new > 1:
                    product = product * (new+1) % MOD
        total += product if 2*k == n else 2*product
    return (total - pow(2, n, MOD) + 2) % MOD


if __name__ == "__main__":
    print(solve(10**7))
