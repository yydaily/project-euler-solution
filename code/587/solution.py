from math import asin, pi, sqrt


def ratio(n):
    y = 1 / (n + 1 + sqrt(2*n))
    t = 1 - n*y
    return (y + t - asin(t)) / (2 - pi/2)


def solve(target):
    lo, hi = 0, 1
    while ratio(hi) >= target:
        hi *= 2
    while hi-lo > 1:
        mid = (lo+hi)//2
        if ratio(mid) < target:
            hi = mid
        else:
            lo = mid
    return hi


if __name__ == "__main__":
    print(solve(0.001))
