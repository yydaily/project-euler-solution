from math import asin, cos, cosh, exp, pi, sqrt


def decay(theta):
    lo, hi = 0.0, 1.0
    for _ in range(60):
        t = (lo + hi) / 2
        if cosh(7*t/2) * cos(theta/2) < -cos(7*theta/2) * cosh(t/2):
            lo = t
        else:
            hi = t
    return (lo + hi) / 2


def gap(a, b, c):
    area = sqrt(a*b*c*(a+b+c))
    for x, y, z in ((a, b, c), (b, c, a), (c, a, b)):
        area -= x*x * asin(sqrt(y*z / ((x+y)*(x+z))))
    return area


def solve():
    lo, hi = pi/4, 4*pi/15
    for _ in range(60):
        theta = (lo + hi) / 2
        t = decay(theta)
        if cosh(4*t) * cos(7*theta/2) > cosh(7*t/2) * cos(4*theta):
            lo = theta
        else:
            hi = theta
    q = exp(-decay((lo + hi) / 2))
    return (gap(1, q, q**8) + gap(1, q**7, q**8)) / (1 - q*q)


if __name__ == "__main__":
    print(f"{solve():.10f}")
