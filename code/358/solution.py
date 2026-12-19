def factors(x):
    p = 2
    while p * p <= x:
        if x % p == 0:
            yield p
            while x % p == 0:
                x //= p
        p += 1
    if x > 1:
        yield x


def solve():
    low, high = 10**11 // 138 + 1, 10**11 // 137
    residue = -pow(56789, -1, 100000) % 100000
    for p in range(low + (residue - low) % 100000, high + 1, 100000):
        if next(factors(p)) != p:
            continue
        if all(pow(10, (p - 1) // q, p) != 1 for q in factors(p - 1)):
            return 9 * (p - 1) // 2


if __name__ == "__main__":
    print(solve())
