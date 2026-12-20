from math import log, sqrt


def solve():
    # The middle point can be the same on both axes or different.
    same = 5/12
    r = (3-sqrt(5))/2
    extra = 1/4-11*r/12-log(1-r)-log(2)/2
    different = 1/3+2*extra
    return (same+2*different)/12


if __name__ == "__main__":
    print(f"{solve():.10f}")
