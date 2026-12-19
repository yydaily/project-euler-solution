from math import lcm


def solve():
    total, multiple = 0, 1
    for s in range(1, 32):
        upper = 4**s - 2
        nxt = lcm(multiple, s+1)
        total += upper//multiple - upper//nxt
        multiple = nxt
    return total


if __name__ == "__main__":
    print(solve())
