# Dependencies: numpy, numba
import numpy as np
from numba import njit

MOD = 1_000_000_993


@njit
def pull(node, following, prod, weight):
    # Stop below the first ancestor shared with the next changed leaf.
    while node and (node ^ following) > 1:
        node //= 2
        left = 2*node
        prod[node] = prod[left]*prod[left+1] % MOD
        weight[node] = (weight[left]+prod[left]*weight[left+1]) % MOD
        following //= 2


@njit
def solve(n):
    # Store the smallest prime factor as its index in the prime list.
    index = np.full(n+1, -1, dtype=np.int32)
    primes = [1]
    for p in range(2, n+1):
        if index[p] != -1:
            continue
        index[p] = len(primes)
        primes.append(p)
        for k in range(p*p, n+1, p):
            if index[k] == -1:
                index[k] = index[p]

    size = 1
    while size < len(primes):
        size *= 2
    primes.append(n+1)
    prod = np.ones(2*size, dtype=np.int64)
    weight = np.zeros(2*size, dtype=np.int64)
    for i in range(len(primes)-1):
        weight[size+i] = primes[i+1]-primes[i]
    for i in range(size-1, 0, -1):
        weight[i] = weight[2*i]+weight[2*i+1]

    total = 2*n  # The two endpoint coefficients are 1.
    for r in range(1, n//2+1):
        a, b, pending = n-r+1, r, 0
        while a > 1 or b > 1:
            i = index[a] if a > 1 else index[b]
            if b > 1:
                i = min(i, index[b])
            p = primes[i]
            node = size+i
            value = prod[node]
            while a % p == 0:
                value *= p
                a //= p
            while b % p == 0:
                value //= p
                b //= p
            if value == prod[node]:
                continue
            # The leaf stores the exact prime power, at most n.
            prod[node] = value
            weight[node] = value*(primes[i+1]-p) % MOD
            pull(pending, node, prod, weight)
            pending = node
        pull(pending, 0, prod, weight)
        total += weight[1] * (1 if 2*r == n else 2)
    return total % MOD


if __name__ == "__main__":
    print(solve(11_111_111))
