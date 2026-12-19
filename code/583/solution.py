from math import gcd
import numpy as np
from numba import njit


@njit
def generate(bound, offsets, legs, fill):
    # Store both orientations of every Pythagorean leg pair.
    for m in range(2, int(bound**0.5) + 1):
        for r in range(1 + m % 2, m, 2):
            a, b = m*m-r*r, 2*m*r
            if a+b > bound:
                break
            if gcd(m, r) != 1:
                continue
            for k in range(1, bound//(a+b)+1):
                for x, y in ((a*k, b*k), (b*k, a*k)):
                    if 2*x <= bound:
                        if fill:
                            offsets[x] -= 1
                            legs[offsets[x]] = y
                        else:
                            offsets[x] += 1


@njit
def solve(perimeter):
    bound = perimeter//2
    offsets = np.zeros(bound//2+2, np.int32)
    generate(bound, offsets, np.empty(0, np.int32), False)
    for i in range(1, len(offsets)):
        offsets[i] += offsets[i-1]
    legs = np.empty(offsets[-1], np.int32)
    generate(bound, offsets, legs, True)

    total = 0
    for x in range(1, bound//2+1):
        start, end = offsets[x], offsets[x+1]
        if end-start < 2:
            continue
        for i in range(start, end):
            y = legs[i]
            if 2*y+x >= bound:
                continue
            side = int((x*x + y*y)**0.5)
            room = bound - x - side
            if room <= y:
                continue
            for j in range(start, end):
                h = legs[j]-y
                if y < h <= room:
                    square = 4*x*x + h*h
                    diag = int(square**0.5)
                    if diag*diag == square:
                        total += 2*(x+h+side)
    return total


if __name__ == "__main__":
    print(solve(10**7))
