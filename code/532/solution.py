from math import asin, cos, hypot, pi, tan, fsum


def length(n, steps=4096):
    h = asin(0.999) / steps
    ratio = 1/tan(pi/n)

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
