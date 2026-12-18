from math import comb


def attainable(wins):
    # At the optimum, the two multipliers are 3*w/1000 and 3*(1000-w)/2000.
    losses = 1000 - wins
    return (6 * wins)**wins * (3 * losses)**losses >= 10**9 * 2000**1000


def solve():
    low, high = 333, 1000
    while high - low > 1:
        mid = (low + high) // 2
        if attainable(mid):
            high = mid
        else:
            low = mid
    favorable = sum(comb(1000, i) for i in range(high, 1001))
    scaled = (favorable * 10**12 + (1 << 999)) >> 1000
    return f"0.{scaled:012d}"


if __name__ == "__main__":
    print(solve())
