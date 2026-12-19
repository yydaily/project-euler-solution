from math import isqrt
from heapq import merge

BASE = 10**12
SCALE = 10**18


def point(hi, lo, k):
    q, r = divmod(k * lo, BASE)
    return (k * hi + q) % BASE * 10**6 + r // 10**6


def changes(hi, lo, a, b, gap):
    k = a
    previous = 0
    while k != b:
        if k > b:
            k -= b
            position = point(hi, lo, k) - gap
            change = -b*hi
        else:
            position = point(hi, lo, k)
            k += a
            change = a*hi
        assert previous + 2 < position < SCALE-gap-2
        previous = position
        yield position, change


def solve(n, gap):
    events = []
    total = 0
    for p in range(2, n + 1):
        if any(p % d == 0 for d in range(2, isqrt(p) + 1)):
            continue
        hi, lo = divmod(isqrt(10**48 // p), BASE)
        a = b = k = 0
        while not a or not b:
            k += 1
            x = point(hi, lo, k)
            assert min(abs(x-gap), abs(x-SCALE+gap), x, SCALE-x) > 2
            if not a and x < gap:
                a = k
            if not b and x > SCALE-gap:
                b = k
        assert a + b < 10**6
        total += a*hi
        events.append(changes(hi, lo, a, b, gap))

    best = total
    last = 0
    for position, change in merge(*events):
        assert position - last > 2
        last = position
        total += change
        best = max(best, total)
    return best / BASE


if __name__ == "__main__":
    print(f"{solve(100, SCALE // 50000):.4f}")
