from math import gcd, lcm


def count(n, divisors):
    coeff = {1: 1}
    for d in divisors:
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
    return sum(c*(n//k) for k, c in coeff.items())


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
        # Process composites before primes to merge shared multiples early.
        key = tuple(sorted(keep, key=lambda d: all(d % k for k in range(2, d))))
        if key not in cache:
            cache[key] = count(n, key)
        total += cache[key]
    return total


if __name__ == "__main__":
    print(solve(64, 10**16))
