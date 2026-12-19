from numba import njit
import numpy as np


@njit
def solve(n):
    sieve = np.ones(n+1, dtype=np.bool_)
    sieve[:2] = False
    for p in range(2, int(n**0.5)+1):
        if sieve[p]:
            sieve[p*p::p] = False
    primes = np.nonzero(sieve)[0]
    residues = np.zeros_like(primes)
    products = np.ones_like(primes)
    found = np.zeros_like(primes)
    for i, p in enumerate(primes):
        # Choose the next mixed-radix digit of the CRT solution.
        a, b, x, y = products[i], p, 1, 0
        while b:
            x, y = y, x-(a//b)*y
            a, b = b, a % b
        digit = (i+1-residues[i])*x % p
        for j in range(i+1, len(primes)):
            q = primes[j]
            residues[j] = (residues[j]+products[j]*digit) % q
            products[j] = products[j]*p % q
            if residues[j] == 0:
                found[j] = q
    return found.sum()


if __name__ == "__main__":
    print(solve(300000))
