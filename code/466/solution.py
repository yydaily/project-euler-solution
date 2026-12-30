from math import gcd, lcm


def count(n, divisors):
    single, shared = [], []
    for d in divisors:
        if all(d == x or gcd(d, x) == 1 for x in divisors):
            single.append(d)
        else:
            shared.append(d)

    single.sort()

    def avoid(limit, start):
        result = limit
        for i in range(start, len(single)):
            d = single[i]
            if d > limit:
                break
            result -= avoid(limit//d, i+1)
        return result

    coeff = {1: 1}
    for d in shared:
        change = {}
        for k, c in coeff.items():
            m = lcm(k, d)
            if m <= n:
                change[m] = change.get(m, 0)-c
        for k, c in change.items():
            new = coeff.get(k, 0)+c
            if new:
                coeff[k] = new
            else:
                coeff.pop(k, None)
    return sum(c*avoid(n//k, 0) for k, c in coeff.items())


def solve(rows, n):
    cache = {}
    total = 0
    for i in range(1, rows+1):
        # Assign a product only to the last row in which it occurs.
        candidates = {j//gcd(i, j) for j in range(i+1, rows+1)}
        keep = []
        for d in sorted(candidates):
            if all(d % k for k in keep):
                keep.append(d)
        key = tuple(keep)
        if key not in cache:
            cache[key] = count(n, key)
        total += cache[key]
    return total


if __name__ == "__main__":
    print(solve(64, 10**16))
