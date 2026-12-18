from math import floor

SCALE = 10**9


def step(value):
    x = value / SCALE
    return floor(2 ** (30.403243784 - x * x))


def solve():
    # Store u_n in billionths, so equality of states is exact.
    previous = -SCALE
    current = step(previous)
    while True:
        following = step(current)
        if following == previous:
            return previous + current
        previous, current = current, following


if __name__ == "__main__":
    whole, fraction = divmod(solve(), SCALE)
    print(f"{whole}.{fraction:09d}")
