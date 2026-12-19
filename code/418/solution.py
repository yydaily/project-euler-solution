from bisect import bisect_left, bisect_right
from math import factorial


def divisors(factors):
    values = [1]
    for p, e in factors:
        values = [v * p**k for k in range(e+1) for v in values]
    return sorted(values)


def solve(n):
    factors = []
    rest = n
    p = 2
    while rest > 1:
        e = 0
        while rest % p == 0:
            rest //= p
            e += 1
        if e:
            factors.append((p, e))
        p += 1
    left = divisors(factors[:4])
    right = divisors(factors[4:])
    lo, hi = 1, n + 1
    while hi - lo > 1:
        mid = (lo + hi) // 2
        if mid**3 <= n:
            lo = mid
        else:
            hi = mid
    root = lo
    width = max(1, root // 100_000)
    while True:
        low, high = max(1, root - width), root + width
        nearby = []
        for x in left:
            start = bisect_left(right, (low+x-1) // x)
            stop = bisect_right(right, high // x)
            nearby.extend(x*y for y in right[start:stop])
        nearby.sort()
        best = None
        for i, a in enumerate(nearby):
            if a > root:
                break
            product = n // a
            for j in range(i, len(nearby)):
                b = nearby[j]
                if b*b > product:
                    break
                c, rem = divmod(product, b)
                if not rem and c <= high and (best is None or c*best[0] < a*best[2]):
                    best = a, b, c
        if best:
            a, b, c = best
            if (low == 1 or low*c <= root*a) and (high >= n or high*a >= (root+1)*c):
                return best
        width *= 2


if __name__ == "__main__":
    print(sum(solve(factorial(43))))
