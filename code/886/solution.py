from math import factorial, gcd

import numpy as np
from numba import njit

MOD = 83456729


def groups(n, start):
    counts = {}
    for x in range(start, n + 1, 2):
        key = 1
        for p in (3, 5, 7, 11, 13, 17):
            if 2*p <= n and x % p == 0:
                key *= p
        counts[key] = counts.get(key, 0) + 1
    return sorted(counts), np.array([counts[k] for k in sorted(counts)])


def levels(counts):
    layers = [[] for _ in range(sum(counts) + 1)]
    strides = np.cumprod([1] + list(counts + 1))
    rank = np.empty(strides[-1], np.int32)
    for code in range(len(rank)):
        size = sum((code // strides[g]) % (c + 1) for g, c in enumerate(counts))
        rank[code] = len(layers[size])
        layers[size].append(code)
    return [np.array(row) for row in layers], rank, strides


@njit
def advance(dp, codes, rank, strides, counts, ok, labelled=True):
    result = np.zeros((len(codes), len(dp), len(counts)), np.int32)
    for i, code in enumerate(codes):
        for g, c in enumerate(counts):
            used = code // strides[g] % (c + 1)
            if used == 0:
                continue
            prev = rank[code - strides[g]]
            for j in range(len(dp)):
                ways = 0
                for h in range(dp.shape[2]):
                    if ok[g, h]:
                        ways += dp[j, prev, h]
                if labelled:
                    ways *= c - used + 1
                result[i, j, g] = ways % MOD
    return result


@njit
def join(dp, codes, rank, strides, counts):
    total = 0
    for i, code in enumerate(codes):
        for g, c in enumerate(counts):
            if code // strides[g] % (c+1) == 0:
                continue
            # Both halves include the same central group.
            other = rank[len(rank)-1-code+strides[g]]
            for j in range(dp.shape[1]):
                total += int(dp[i, j, g])*int(dp[other, dp.shape[1]-1-j, g]) % MOD
    return total % MOD


def solve(n):
    keys, counts = zip(groups(n, 2), groups(n, 3))
    tables = [levels(c) for c in counts]
    ok = [np.array([[gcd(x, y) == 1 for y in keys[1-s]] for x in keys[s]])
          for s in range(2)]
    dp = np.ones((1, 1, 1), np.int32)
    steps = n//2 if n % 2 == 0 else n-1
    for i in range(steps):
        s = i % 2
        layers, rank, strides = tables[s]
        codes = layers[i // 2 + 1]
        dp = advance(dp, codes, rank, strides, counts[s], ok[s], False)
    total = join(dp, codes, rank, strides, counts[s]) if n % 2 == 0 else int(dp.sum())
    for side in counts:
        for c in side:
            total = total*factorial(c) % MOD
    return int(total % MOD)


if __name__ == "__main__":
    print(solve(34))
