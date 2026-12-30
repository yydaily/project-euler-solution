from collections import defaultdict
from heapq import heappop, heappush

UNIT = 10**16
DIAG = 14142135623730950


def gain(x, a, b):
    return x*(a/(x-UNIT)+b/(x-DIAG))/(2*UNIT)


def refine(left, right, a, b, c, d, best):
    # a,b and c,d are the winning lengths at the two endpoints.
    if gain(left, c, d) <= best+1e-11 or right-left <= 1:
        return best
    mid = (left+right)//2
    t = (mid-left)/(right-left)
    u, v = a+(c-a)*t, b+(d-b)*t
    best = max(best, gain(mid, u, v))
    best = refine(left, mid, a, b, u, v, best)
    return refine(mid, right, u, v, c, d, best)


def solve(low, high):
    limit = high*UNIT
    points = [0]
    changes = {}
    slopes = defaultdict(int)
    active = defaultdict(int)
    starts = []
    old = -1
    while points:
        x = heappop(points)
        while points and points[0] == x:
            heappop(points)
        # A row is final before its first use, and expires after the second.
        for row in (changes.get(x-UNIT), changes.pop(x-DIAG, None)):
            if row:
                for value, delta in row.items():
                    active[value] += delta
        g = 0
        while active[g]:
            g += 1
        if g == old:
            continue
        starts.append((x, g, old))
        for y, h, prev in starts:
            if y > limit-UNIT-x:
                break
            s = x+y
            if s not in changes:
                changes[s] = defaultdict(int)
                heappush(points, s+UNIT)
                if s+DIAG <= limit:
                    heappush(points, s+DIAG)
            row = changes[s]
            row[g ^ h] += 1
            if prev >= 0:
                row[old ^ prev] -= 1
            dot = (g == h)-(old == h)-(g == prev)+(prev >= 0 and old == prev)
            if dot:
                slopes[s] += dot*(1 if x == y else 2)
        old = g

    events = sorted({low*UNIT, limit} |
                    {x+s for x in slopes if slopes[x] for s in (UNIT, DIAG) if x+s <= limit})
    a = b = da = db = last = 0
    best = 0.0
    for x in events:
        c, d = a+da*(x-last), b+db*(x-last)
        if x >= low*UNIT:
            best = max(best, gain(x, c, d))
            if last >= low*UNIT:
                best = refine(last, x, a, b, c, d, best)
        da += slopes.get(x-UNIT, 0)
        db += slopes.get(x-DIAG, 0)
        last, a, b = x, c, d
    return best


if __name__ == "__main__":
    print(f"{solve(200, 500):.8f}")
