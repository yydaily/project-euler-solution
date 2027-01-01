from bisect import bisect_left
from decimal import Decimal


def groups(p, end, x=1, y=1):
    if p == end:
        yield x, y
        return
    a, b = p, 100 - p
    yield from groups(p + 1, end, x*b*b, y*a*a)
    yield from groups(p + 1, end, x*a*a, y*b*b)
    yield from groups(p + 1, end, x*2*a*b, y*2*a*b)


def solve():
    # Distinct ratios are separated by more than 2**-350.
    rows = sorted(((x << 350) // y, x, y) for x, y in groups(25, 37) if x < y)
    keys = [key for key, _, _ in rows]
    prefix = [0]
    suffix = [10000**12]
    for _, x, y in rows:
        prefix.append(prefix[-1] + y)
        suffix.append(suffix[-1] - x)
    del rows

    total = 0
    for x, y in groups(37, 50):
        if x < y:
            continue
        i = bisect_left(keys, (y << 350) // x)
        mult = 1 if x == y else 2
        total += mult * (x * suffix[i] + y * prefix[i])
    return Decimal(total) / Decimal(2 * 10000**25)


if __name__ == "__main__":
    print(f"{solve():.10f}")
