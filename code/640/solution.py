import numpy as np
from numba import njit


@njit
def solve(faces):
    states = 1 << (2*faces)
    a = np.zeros(states)
    b = np.zeros(states)
    while True:
        error = 0.0
        for mask in range(1, states):
            total = 0.0
            for x in range(1, faces+1):
                for y in range(1, faces+1):
                    total += min(a[mask ^ (1 << (x-1))],
                                 a[mask ^ (1 << (y-1))],
                                 a[mask ^ (1 << (x+y-1))])
            b[mask] = 1+total/(faces*faces)
            error = max(error, b[mask]-a[mask])
        if error < 1e-11:
            return b[-1]
        a, b = b, a


if __name__ == "__main__":
    print(f"{solve(6):.6f}")
