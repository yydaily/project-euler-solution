import numpy as np

MOD = 10**9


def multiply(a, b):
    # Eight products of residues fit in a signed 64-bit accumulator.
    result = np.zeros((len(a), b.shape[1]), dtype=np.int64)
    for k in range(0, len(b), 8):
        result += (a[:, k:k+8] @ b[k:k+8]) % MOD
    return result % MOD


def solve(limit):
    initial = np.array([1, 1, 1, 2, 6, 14, 28, 56], dtype=np.int64)
    step = np.eye(8, k=1, dtype=np.int64)
    step[7] = [-1, -1, 0, 1, 1, 2, -1, 2]
    step %= MOD
    mat = np.eye(8, dtype=np.int64)
    coeff = np.zeros((8, 8, 8), dtype=np.int64)

    for bit in bin(limit)[2:]:
        # Two equal blocks contribute P(x) + P(mat @ x).
        shifted = coeff
        for _ in range(3):
            shifted = ((shifted @ mat) % MOD).transpose(2, 0, 1)
        coeff = (coeff + shifted) % MOD
        mat = multiply(mat, mat)
        if bit == '1':
            # Append the cube of the first component after both blocks.
            row = mat[0]
            square = np.outer(row, row) % MOD
            coeff = (coeff + square[:, :, None]*row) % MOD
            mat = multiply(step, mat)

    return int(coeff @ initial @ initial @ initial) % MOD


if __name__ == "__main__":
    print(solve(10**14))
