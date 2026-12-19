from math import expm1


def balance(t):
    # Scaled difference, with expm1 preserving small terms.
    value = -expm1(-15*t)/t
    u = t
    for _ in range(100):
        value += expm1(-u)/(2*u)
        u *= 2
    return value


def solve():
    lo, hi = 1e-9, 4e-9
    for _ in range(40):
        mid = (lo+hi)/2
        if balance(mid) < 0:
            lo = mid
        else:
            hi = mid

    # Widen the bracket and check the signs away from rounding noise.
    lo -= 1e-18
    hi += 1e-18
    if not (balance(lo) < -1e-11 and balance(hi) > 1e-11):
        raise ArithmeticError("uncertain root bracket")
    lower = -expm1(-lo*(10**9-14))
    upper = -expm1(-hi*(10**9-1))
    if round(lower, 7) != round(upper, 7):
        raise ArithmeticError("ruin bounds too wide")
    return lower


if __name__ == "__main__":
    print(f"{solve():.7f}")
