from math import comb

import numpy as np

MOD = 10**9


def multiply(a, b):
    # NumPy 的 int64 在完整点积中可能溢出。每次最多累加 8 个乘积。
    result = np.zeros((a.shape[0], b.shape[1]), dtype=np.int64)
    for k in range(0, a.shape[1], 8):
        result = (result + a[:, k:k + 8] @ b[k:k + 8, :]) % MOD
    return result


def solve(m, length):
    frogs = 2 * m
    states = [(a, b) for a in range(frogs + 1) for b in range(frogs - a + 1)]
    index = {state: i for i, state in enumerate(states)}
    n = len(states)
    full = np.zeros((n, n), dtype=np.int64)
    skip = np.zeros_like(full)
    for src, (a, b) in enumerate(states):
        c = frogs - a - b
        for one in range(a + 1):
            for two in range(a - one + 1):
                dst = index[b + one, c + two]
                ways = comb(a, one) * comb(a - one, two)
                if b + one == 0:
                    skip[src, dst] = ways
                else:
                    full[src, dst] = ways

    start = index[frogs, 0]
    row = np.zeros((1, n), dtype=np.int64)
    missed = np.zeros_like(row)
    row[0, start] = 1
    steps = length - 1
    while steps:
        if steps & 1:
            missed = (multiply(row, skip) + multiply(missed, full)) % MOD
            row = multiply(row, full)
        steps >>= 1
        if steps:
            skip = (multiply(full, skip) + multiply(skip, full)) % MOD
            full = multiply(full, full)
    return int((row[0, start] + missed[0, start]) % MOD)


if __name__ == "__main__":
    print(solve(10, 10**12))
