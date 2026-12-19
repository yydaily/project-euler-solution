"""Generate and verify independent look-and-say blocks. Requires NumPy."""
from itertools import groupby

import numpy as np

MASK = (1 << 30) - 1


def say(s):
    return "".join(str(len(list(run))) + digit for digit, run in groupby(s))


def candidate(last, right):
    # A short trial only proposes cuts. The finite graph below certifies them.
    for _ in range(15):
        if last == right[0]:
            return False
        right = say(right)
    return True


def blocks():
    parts = ["1"]
    moves = []
    for part in parts:
        s = say(part)
        start = 0
        row = []
        for end in range(1, len(s) + 1):
            if end < len(s) and not candidate(s[end-1], s[end:]):
                continue
            piece = s[start:end]
            if piece not in parts:
                parts.append(piece)
            row.append(parts.index(piece))
            start = end
        moves.append(row)

    for row in moves:
        for a, b in zip(row, row[1:]):
            for _ in parts:
                if parts[a][-1] == parts[b][0]:
                    raise ValueError("Unstable block boundary")
                b = moves[b][0]
    return parts, moves


def counts(n):
    parts, moves = blocks()
    matrix = np.zeros((len(parts), len(parts)), dtype=np.uint64)
    for i, row in enumerate(moves):
        for j in row:
            matrix[i, j] += 1
    vector = np.zeros(len(parts), dtype=np.uint64)
    vector[0] = 1
    steps = n - 1
    while steps:
        if steps & 1:
            vector = (vector @ matrix) & MASK
        steps >>= 1
        if steps:
            matrix = (matrix @ matrix) & MASK
    return [sum(int(v) * s.count(d) for v, s in zip(vector, parts)) & MASK
            for d in "123"]


if __name__ == "__main__":
    print(*counts(10**12), sep=",")
