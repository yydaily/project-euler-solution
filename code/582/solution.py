from math import isqrt


def solve(limit):
    total = 0
    for d in range(1, 101):
        for seed in range(1, d+1):
            square = d*d + 3*seed*seed
            x, y = isqrt(square), seed
            if x*x != square:
                continue
            while True:
                x, y = 2*x + 3*y, x + 2*y
                if x > 2*limit:
                    break
                if x % 2 == 0:
                    total += 1
    return total


if __name__ == "__main__":
    print(solve(10**100))
