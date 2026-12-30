import numpy as np
from numba import njit


@njit
def solve(faces):
    states = 1 << (2*faces)
    value = np.zeros(states)
    while True:
        error = 0.0
        for mask in range(1, states):
            total = 0.0
            for x in range(1, faces+1):
                vx = value[mask ^ (1 << (x-1))]
                total += min(vx, value[mask ^ (1 << (2*x-1))])
                # Swapping the dice leaves all choices unchanged.
                for y in range(1, x):
                    total += 2*min(vx, value[mask ^ (1 << (y-1))],
                                   value[mask ^ (1 << (x+y-1))])
            v = 1+total/(faces*faces)
            error = max(error, v-value[mask])
            value[mask] = v
        if error < 1e-11:
            return value[-1]


if __name__ == "__main__":
    print(f"{solve(6):.6f}")
