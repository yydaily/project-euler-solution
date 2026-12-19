from itertools import combinations_with_replacement, product
import numpy as np

MOD = 10**9


def multiply(a, b):
    # Eight products of residues fit in a signed 64-bit accumulator.
    result = np.zeros((len(a), b.shape[1]), dtype=np.int64)
    for k in range(0, len(b), 8):
        result += (a[:, k:k+8] @ b[k:k+8]) % MOD
    return result % MOD


def solve(limit):
    initial = [1, 1, 1, 2, 6, 14, 28, 56]
    # The eight-term recurrence comes from the three-stone frontier.
    coeff = [-1, -1, 0, 1, 1, 2, -1, 2]
    forms = [[(i+1, 1)] for i in range(7)]+[list(enumerate(coeff))]
    triples = list(combinations_with_replacement(range(8), 3))
    index = {t: i for i, t in enumerate(triples, 1)}
    dim = len(triples)+1
    matrix = np.zeros((dim, dim), dtype=np.int64)
    state = np.zeros((dim, 1), dtype=np.int64)
    matrix[0, 0] = matrix[0, 1] = 1  # accumulate the first cube
    for (i, j, k), row in index.items():
        state[row, 0] = initial[i]*initial[j]*initial[k]
        for (a, x), (b, y), (c, z) in product(forms[i], forms[j], forms[k]):
            col = index[tuple(sorted((a, b, c)))]
            matrix[row, col] += x*y*z
    matrix %= MOD

    while limit:
        if limit & 1:
            state = multiply(matrix, state)
        limit //= 2
        if limit:
            matrix = multiply(matrix, matrix)
    return int(state[0, 0])


if __name__ == "__main__":
    print(solve(10**14))
