from collections import defaultdict
from math import isqrt

import numpy as np

MOD = 10**16+61


def solve(n, digits):
    # The requested suffixes are not divisible by five.
    twos = min(len(str(digits)), (digits & -digits).bit_length()-1)
    factor = 1 << twos
    m = 10**len(str(digits))//factor
    units = np.arange(1, m, 1 if m%2 else 2, dtype=np.int64)
    units = units[units % 5 != 0]
    index = np.zeros(m, dtype=np.intp)
    index[units] = np.arange(len(units))
    dp = np.zeros(len(units), dtype=np.int64)
    if digits % 5:
        dp[index[digits//factor]] = 1

    prime = np.ones(n+1, dtype=bool)
    for p in range(2, isqrt(n)+1):
        if prime[p]:
            prime[p*p::p] = False
    groups = defaultdict(list)
    for p in (np.flatnonzero(prime[2:]) + 2).tolist():
        if p == 5:
            continue
        terms, q = 1, n
        while q:
            q //= p
            terms += q
        if p == 2:
            terms -= twos
            if terms <= 0:
                return 0
            if m % 2 == 0:
                continue
        groups[p % m].append(terms)

    # Equal residues share the first permutation, regardless of the exponent.
    # Each entry is below bound * MOD, and 900 * MOD fits in int64.
    bound = 1
    for p, lengths in groups.items():
        perm = index[units*p % m]
        square = perm[perm]
        for terms in lengths:
            if bound * terms > 900:
                dp %= MOD
                bound = 1
            row = dp
            shift = perm
            for bit in bin(terms)[3:]:
                result = row + row[shift]
                shift = square if shift is perm else shift[shift]
                if bit == "1":
                    result += dp[shift]
                    shift = shift[perm]
                if terms > 900:
                    result %= MOD
                row = result
            dp = row
            if terms <= 900:
                bound *= terms
    return int(dp[0]) % MOD


if __name__ == "__main__":
    print(solve(10**6, 65432))
