from math import asin, atan, atanh, cos, fsum, hypot, pi, sqrt, tan


def length(n, steps=None):
    r = 0.999
    ratio = 1/tan(pi/n)
    if steps is None:
        v = r/sqrt(1+ratio*ratio-r*r)
        return atan(v) + ratio*atanh(ratio*v)

    # An explicit step count still selects Simpson's rule for cross-checks.
    h = asin(r) / steps

    def speed(i):
        return hypot(1, ratio/cos(i*h))

    middle = fsum((4 if i % 2 else 2)*speed(i) for i in range(1, steps))
    return h*(speed(0)+middle+speed(steps))/3


def solve():
    lo, hi = 2, 4
    while length(hi) <= 1000:
        hi *= 2
    while hi-lo > 1:
        mid = (lo+hi)//2
        if length(mid) > 1000:
            hi = mid
        else:
            lo = mid
    return hi * length(hi)


if __name__ == "__main__":
    print(f"{solve():.2f}")
