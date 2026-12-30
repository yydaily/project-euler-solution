import numpy as np
from numba import njit

MOD = 10**9 + 7


def transitions(width):
    start = tuple(range(width))
    states = [start]
    index = {start: 0}

    def number(labels):
        names = {}
        key = tuple(names.setdefault(x, len(names)) for x in labels)
        if key not in index:
            index[key] = len(states)
            states.append(key)
        return index[key]

    moves = []
    for state in states:
        row = []
        for j in range(width):
            # Forget the old vertex, then introduce a singleton.
            row.append(number(state[:j]+(width,)+state[j+1:]))
            if j:
                row.append(number(state[j-1] if x == state[j] else x for x in state))
            else:
                row.append(0)
        moves.append(row)
    return np.array(moves).T.copy(), np.array([len(set(s)) for s in states])


@njit
def evaluate(rows, cols, moves, blocks):
    # Evaluate all the interpolation nodes together.
    degree = rows*cols+1
    dp = np.zeros((len(blocks), degree+1), dtype=np.int64)
    dp[0, 1:] = 1
    for row in range(rows):
        for op in range(2*cols):
            vertical = op % 2 == 0
            if (vertical and row == 0) or op == 1:
                continue
            # Every destination is a fixed point. Apply its own contribution first.
            for i in range(len(blocks)):
                if moves[op, i] != i:
                    continue
                for q in range(1, degree+1):
                    dp[i, q] = (q-1)*(dp[i, q] % MOD) if vertical else 0
            for i in range(len(blocks)):
                dest = moves[op, i]
                if dest == i:
                    continue
                for q in range(1, degree+1):
                    v = dp[i, q] % MOD
                    dp[i, q] = -v if vertical else v
                    dp[dest, q] -= dp[i, q]


    values = np.zeros(degree+1, dtype=np.int64)
    for i in range(len(blocks)):
        for q in range(1, degree+1):
            v = dp[i, q]
            for _ in range(blocks[i]):
                v = v*q % MOD
            values[q] += v
    return values % MOD


def solve(rows, cols, n):
    values = evaluate(rows, cols, *transitions(cols))
    prefix = total = 0
    for i, value in enumerate(values):
        prefix = (prefix+int(value)) % MOD
        numerator = denominator = 1
        for j in range(len(values)):
            if i != j:
                numerator = numerator*(n-j) % MOD
                denominator = denominator*(i-j) % MOD
        total += prefix*numerator*pow(denominator, -1, MOD)
    return total % MOD


if __name__ == "__main__":
    print(solve(10, 9, 1112131415))
