import numpy as np
from numba import njit


@njit
def solve(n):
    transition = np.empty((8, 3), dtype=np.int64)
    for s in range(8):
        a = s & 3
        for b in range(1, 4):
            flip = a != 0 and (a == b or b == a % 3 + 1)
            transition[s, b-1] = s ^ b ^ (4 if flip else 0)

    seed = 88888888
    freq = np.zeros(8, dtype=np.int64)
    for _ in range(n):
        state = 0
        for _ in range(50):
            state = transition[state, seed % 3]
            seed = 8888*seed % 888888883
        freq[state] += 1
    answer = 0
    for s in range(8):
        inverse = s if s & 3 == 0 else s ^ 4
        answer += freq[s]*freq[inverse]
    return answer


if __name__ == "__main__":
    print(solve(1000000))
