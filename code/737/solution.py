from math import acos, asin, pi, sqrt

from numba import njit


@njit
def solve(loops):
    target = 2 * pi * loops
    h = angle = h_error = angle_error = 0.0
    i = 1
    while True:
        term = 1.0 / i - h_error
        updated = h + term
        h_error = (updated - h) - term
        h = updated
        if angle + pi / 2 > target and angle + acos(sqrt(h/i)/2) > target:
            return i + 1

        z = (1 - h/(4*i)) / ((i+1)*h + 1)
        delta = asin(sqrt(z)) if i < 100000 else sqrt(z) * (1 + z*(1/6 + z*3/40))
        term = delta - angle_error
        updated = angle + term
        angle_error = (updated - angle) - term
        angle = updated
        i += 1


if __name__ == "__main__":
    print(solve(2020))
