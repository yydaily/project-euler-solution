import numpy as np
from numba import njit

MOD = 10**9 + 7


def automaton():
    states = [(1, 0)]
    index = {states[0]: 0}
    edges = []
    for mask, gap in states:
        row = []
        for digit in range(10):
            if gap+digit > 10:
                break
            moved = mask << digit
            next_gap = 0 if moved & 1024 else gap+digit
            state = ((moved & 1023) | 1, next_gap)
            if state not in index:
                index[state] = len(states)
                states.append(state)
            row.append(index[state])
        edges.append(row + [-1]*(10-len(row)))
    return np.array(edges), np.array([gap == 0 for mask, gap in states])


@njit
def sequence(edges, accept):
    size = len(edges)
    dp = np.zeros(size, dtype=np.int64)
    dp[0] = 1
    values = np.zeros(2*size, dtype=np.int64)
    for i in range(len(values)):
        nxt = np.zeros_like(dp)
        for j in range(size):
            v = dp[j] % MOD
            if accept[j]:
                values[i] += v
            for dest in edges[j]:
                if dest < 0:
                    break
                nxt[dest] += v
        values[i] %= MOD
        dp = nxt
    return values


def recurrence(values):
    # Berlekamp-Massey, with constant coefficient 1.
    c = np.zeros(len(values)+1, dtype=np.int64)
    c[0] = 1
    old = c[:1].copy()
    degree, shift, last = 0, 1, 1
    for i in range(len(values)):
        delta = int(((c[:degree+1]*values[i-degree:i+1][::-1]) % MOD).sum() % MOD)
        if delta:
            factor = delta*pow(last, -1, MOD) % MOD
            if 2*degree <= i:
                saved = c[:degree+1].copy()
            span = c[shift:shift+len(old)]
            span[:] = (span - factor*old[:len(span)]) % MOD
            if 2*degree <= i:
                degree, old, last, shift = i+1-degree, saved, delta, 0
        shift += 1
    return (-c[1:degree+1]) % MOD


@njit
def power_x(n, coeff):
    # x^n modulo the characteristic polynomial, low coefficient first.
    k = len(coeff)
    result = np.zeros(2*k, dtype=np.int64)
    result[0] = 1
    bit = 1
    while bit <= n//2:
        bit *= 2
    while bit:
        prod = np.zeros_like(result)
        shift = 1 if n & bit else 0
        for i in range(k):
            if result[i]:
                # Each off-diagonal product appears twice in a square.
                diag = 2*i+shift
                prod[diag] = (prod[diag]+result[i]*result[i]) % MOD
                for j in range(i+1, k):
                    pos = i+j+shift
                    prod[pos] = (prod[pos]+2*result[i]*result[j]) % MOD
        for i in range(2*k-1, k-1, -1):
            if prod[i]:
                for j in range(k):
                    prod[i-1-j] = (prod[i-1-j]+prod[i]*coeff[j]) % MOD
        result = prod
        bit //= 2
    return result[:k]


def solve(n):
    values = sequence(*automaton())
    coeff = recurrence(values)
    weights = power_x(n, coeff)
    # Drop the all-zero word.
    return (int(((weights*values[:len(coeff)]) % MOD).sum())-1) % MOD


if __name__ == "__main__":
    print(solve(10**18))
