import numpy as np
from numba import njit

MOD = 10**9+7


@njit
def counts(limit):
    root = int(limit**0.5)
    prime = np.ones(root+1, np.bool_)
    prime[::2] = False
    prime[:2] = False
    for p in range(3, root+1, 2):
        if prime[p]:
            prime[p*p::2*p] = False
    primes = np.nonzero(prime)[0]
    block = max(32768, root)
    factors = np.empty(block, np.int32)
    omega = np.empty(block, np.uint8)
    c = np.zeros(16, np.int64)
    n = limit*limit
    for lo in range(1, limit+1, 2*block):
        size = min(block, (limit-lo)//2+1)
        factors[:size] = 1
        omega[:size] = 0
        for p in primes:
            for step in (p, p*p):
                first = (lo+step-1)//step*step
                if first % 2 == 0:
                    first += step
                for j in range((first-lo)//2, size, step):
                    if step == p:
                        factors[j] *= p
                        omega[j] += 1
                    else:
                        factors[j] = 0

        # Pair each odd squarefree d with 2*d. At most one large prime remains.
        for j in range(size):
            if factors[j] == 0:
                continue
            d = lo+2*j
            k = omega[j] + (factors[j] < d)
            q = n//(d*d)
            c[k] += q
            c[k+1] += q//4

    for j in range(15, 0, -1):
        choose = 1
        for i in range(j-1, -1, -1):
            choose = choose*(i+1)//(j-i)
            c[i] -= choose*c[j]
    return c


if __name__ == "__main__":
    product = 1
    for v in counts(10**8):
        if v:
            product = product*int(v) % MOD
    print(product)
