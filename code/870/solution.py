import numpy as np
from numba import njit


@njit
def transition(index):
    # Row zero holds L. The other rows store index pairs for strict prefix minima.
    buf = np.ones((3, 128), dtype=np.int64)
    a = b = 1
    i = j = size = 0
    for _ in range(1, index):
        first = i
        num = den = 0
        if size:
            num = buf[0, buf[1, size-1]]
            den = buf[0, buf[2, size-1]]
        while True:
            x = buf[0, i]
            if x*b > a*buf[0, j]:
                if den == 0 or x*den < num*buf[0, j]:
                    buf[1, size], buf[2, size] = i, j
                    num, den = x, buf[0, j]
                    size += 1
                j += 1
                if j > first:
                    break
            else:
                first = i
            if i+1 == buf.shape[1]:
                buf = np.concatenate((buf, buf), axis=1)
            buf[0, i+1] = x+buf[0, j]
            i += 1
        # At equality the previous step size still suffices. Resume here.
        size -= 1
        i, j = buf[1, size], buf[2, size]
        a, b = buf[0, i], buf[0, j]
    return a, b


def solve(index):
    a, b = transition(index)
    return f"{a/b:.10f}"


if __name__ == "__main__":
    print(solve(123456))
