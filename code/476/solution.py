from math import pi, sqrt
from numba import njit


@njit
def solve(n):
    total = correction = 0.0
    count = 0
    for a in range(1, n//2+1):
        for b in range(a, n-a+1):
            group = 0.0
            for c in range(b, a+b):
                s = (a+b+c)*0.5
                x, y, z = s-a, s-b, s-c
                r2 = x*y*z/s
                u, v = sqrt(y*z/(b*c)), sqrt(x*z/(a*c))
                first, second = (1-u)/(1+u), (1-v)/(1+v)
                third = max(first*first, second)
                group += r2*(1+first*first+third*third)
            # Compensate when accumulating rows of different magnitudes.
            add = group-correction
            new_total = total+add
            correction = (new_total-total)-add
            total = new_total
            count += a
    return pi*total/count


if __name__ == "__main__":
    print(f"{solve(1803):.5f}")
