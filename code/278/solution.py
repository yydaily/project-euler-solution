from math import isqrt


def solve(limit):
    total = singles = pairs = count = 0
    for r in range(2, limit):
        if any(r % d == 0 for d in range(2, isqrt(r) + 1)):
            continue
        total += (2*r - 1)*pairs - r*(count - 1)*singles
        pairs += r*singles
        singles += r
        count += 1
    return total


if __name__ == "__main__":
    print(solve(5000))
