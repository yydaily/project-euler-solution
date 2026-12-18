from math import isqrt


def solve(limit):
    last = (isqrt(4 * limit - 7) - 1) // 2
    total = 1 + last * (last + 1) * (last + 2) // 3 + last - 3
    longer = set()
    base = 2
    while True:
        x = ((base + 1) * base + 1) * base + 1
        if x >= limit:
            break
        while x < limit:
            # A three-digit repunit has 4x-3 = (2b+1)^2.
            if isqrt(4 * x - 3)**2 != 4 * x - 3:
                longer.add(x)
            x = x * base + 1
        base += 1
    return total + sum(longer)


if __name__ == "__main__":
    print(solve(10**12))
