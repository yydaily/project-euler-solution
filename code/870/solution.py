import numpy as np
from numba import njit


@njit
def transition(index):
    losing = np.ones(128, dtype=np.int64)
    a = b = 1
    for _ in range(1, index):
        num, den = 0, 1
        i = j = first = 0
        while True:
            x = losing[i]
            if x*b > a*losing[j]:
                j += 1
            else:
                first = i
            if j > 0 and (num == 0 or x*den < num*losing[j-1]):
                num, den = x, losing[j-1]
            # Later candidate ratios are weighted averages of earlier ones.
            if j > first:
                break
            if i+1 == len(losing):
                losing = np.concatenate((losing, losing))
            losing[i+1] = x+losing[j]
            i += 1
        a, b = num, den
    return a, b


def solve(index):
    a, b = transition(index)
    return f"{a/b:.10f}"


if __name__ == "__main__":
    print(solve(123456))
