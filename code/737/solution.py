from math import acos, asin, log, pi, sqrt

from numba import njit


@njit
def solve(loops):
    scale = 1 << 20
    target = 2*pi*loops
    h = angle = h_error = angle_error = 0.0
    i = 1
    finish = False
    while True:
        # Approximate each odd-sized block by its central angle.
        size = 1 if finish else 2*(i//scale)+1
        m = i + size//2
        if i < scale:
            term = 1.0/i - h_error
            updated = h + term
            h_error = (updated-h) - term
            h = updated
        else:
            h = log(m) + 0.5772156649015329 + 0.5/m

        z = (1-h/(4*m))/((m+1)*h+1)
        increment = size*asin(sqrt(z))
        if size > 1 and angle + increment + pi/2 >= target - 1e-6:
            finish = True
            continue
        if size == 1 and angle + pi/2 > target and angle + acos(sqrt(h/i)/2) > target:
            return i + 1
        term = increment - angle_error
        updated = angle + term
        angle_error = (updated-angle) - term
        angle = updated
        i += size


if __name__ == "__main__":
    print(solve(2020))
