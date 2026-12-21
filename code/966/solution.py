from math import atan2, pi, sqrt
from numba import njit


@njit
def clipped(t, d, length, r2):
    # Projection along the edge and signed distance to its line.
    if r2 <= d*d:
        return 0.0
    half = sqrt(r2-d*d)
    return max(0.0, min(length, t+half) - max(0.0, t-half)) / length


@njit
def correction(t, d, length, r2):
    half = sqrt(max(0.0, r2-d*d))
    lo, hi = max(-t, -half), min(length-t, half)
    if lo >= hi:
        return 0.0
    angle = atan2(hi, d) - atan2(lo, d)
    return (d*(hi-lo) - r2*angle)/2


@njit
def area(a, b, c, steps):
    u = (b*b+c*c-a*a)/(2*c)
    v = c-u
    h = sqrt(b*b-u*u)
    r2 = c*h/(2*pi)
    bottom, top = 0.0, h
    for _ in range(steps):
        y = (bottom+top)/2
        lo, hi = 0.0, float(c)
        for _ in range(steps):
            x = (lo+hi)/2
            left = clipped((u*x+h*y)/b, (h*x-u*y)/b, b, r2)
            right = clipped((v*(c-x)+h*y)/a, (h*(c-x)-v*y)/a, a, r2)
            if left > right or (left == right and x < u):
                lo = x
            else:
                hi = x
        if c*clipped(x, y, c, r2) > u*left + v*right:
            bottom = y
        else:
            top = y
    return (c*h/2 + correction(x, y, c, r2)
            + correction((u*x+h*y)/b, (h*x-u*y)/b, b, r2)
            + correction((v*(c-x)+h*y)/a, (h*(c-x)-v*y)/a, a, r2))


@njit
def solve(limit, steps):
    total = 0.0
    for a in range(1, limit//3+1):
        for b in range(a, (limit-a)//2+1):
            for c in range(b, min(a+b, limit-a-b+1)):
                total += area(a, b, c, steps)
    return total


if __name__ == "__main__":
    print(f"{solve(200, 40):.2f}")
