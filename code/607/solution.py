from math import sqrt

TARGET = 50 * sqrt(2)
STRIPS = [(10, TARGET-50)] + [(v, 10) for v in range(9, 4, -1)]


def solve():
    lo, hi = 0.0, 0.1
    for _ in range(60):
        mid = (lo+hi)/2
        offset = sum(w*v*mid/sqrt(1-(v*mid)**2) for v, w in STRIPS)
        if offset < TARGET:
            lo = mid
        else:
            hi = mid
    return sum(w/(v*sqrt(1-(v*lo)**2)) for v, w in STRIPS)


if __name__ == "__main__":
    print(f"{solve():.10f}")
