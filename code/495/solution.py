import numpy as np
from numba import njit

MOD = 1_000_000_007


@njit
def partitions(left, minimum, repeat, depth, rows, exponents, inv):
    if left == 0:
        value = 1
        for e in exponents:
            value = value*rows[depth, e] % MOD
        return value

    total = 0
    upper = left
    if depth == 0:
        for e in exponents:
            if 0 < e < upper:
                upper = e
    for length in range(minimum, upper+1):
        if length < left < 2*length:
            continue
        copies = repeat+1 if length == minimum else 1
        if length == left:
            # Only the requested coefficients are read at a leaf.
            for e in exponents:
                acc = 0
                for j in range(e, -1, -length):
                    acc += rows[depth, j]
                rows[depth+1, e] = acc % MOD
        else:
            # Append a factor 1/(1-x^length) to the generating function.
            for e in range(rows.shape[1]):
                v = rows[depth, e]
                if e >= length:
                    v += rows[depth+1, e-length]
                rows[depth+1, e] = v-MOD if v >= MOD else v
        value = partitions(left-length, length, copies, depth+1, rows, exponents, inv)
        value = value*inv[length] % MOD*inv[copies] % MOD
        total += value if length % 2 else -value
    return total % MOD


def count(exponents, k):
    inv = np.array([0]+[pow(i, -1, MOD) for i in range(1, k+1)], dtype=np.int64)
    rows = np.zeros((k+1, max(exponents)+1), dtype=np.int64)
    rows[0, 0] = 1
    return partitions(k, 1, 0, 0, rows, np.array(exponents), inv)


def solve(n, k):
    prime = [True]*(n+1)
    exponents = []
    for p in range(2, n+1):
        if not prime[p]:
            continue
        for j in range(p*p, n+1, p):
            prime[j] = False
        e, q = 0, n
        while q:
            q //= p
            e += q
        exponents.append(e)
    return count(exponents, k)


if __name__ == "__main__":
    print(solve(10000, 30))
