from math import gcd


def factors(x):
    p = 2
    while p*p <= x:
        while x % p == 0:
            yield p
            x //= p
        p += 1 if p == 2 else 2
    if x > 1:
        yield x


def swaps(rows, parts):
    powers = {}
    size = 1
    for part in parts:
        size *= part
        for p in factors(part):
            powers[p] = powers.get(p, 0) + 1

    cycles = [(1, 1)]
    for p, e in powers.items():
        q = 1
        old = len(cycles)
        primes = set(factors(p-1)) | {p}
        for _ in range(e):
            q *= p
            phi = order = q - q // p
            for r in primes:
                while order % r == 0 and pow(rows, order // r, q) == 1:
                    order //= r
            local = phi // order
            for i in range(old):
                length, count = cycles[i]
                g = gcd(length, order)
                cycles.append((length // g * order, count * local * g))
    return size - sum(count for _, count in cycles)


def solve():
    total = 0
    for n in range(2, 101):
        for m in range(n, 101):
            x = n*m
            total += swaps(n**4, (x-1, x+1, x*x+1))
    return total


if __name__ == "__main__":
    print(solve())
