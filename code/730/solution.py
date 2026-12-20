from math import gcd, isqrt

from numba import njit


@njit
def descendants(p, q, r, limit):
    count = 0
    while True:
        count += 1
        gap = q - p
        if 7*r - 5*gap > limit:
            return count
        if 7*r + 5*gap <= limit:
            if gap:
                step = 2*(r + gap)
                count += descendants(step - q, step + p, step + r, limit)
            if 7*r + 5*(p + q) <= limit:
                step = 2*(r + p + q)
                count += descendants(step - q, step - p, step + r, limit)
        # Continue along the cheapest branch without growing the stack.
        step = 2*(r - gap)
        p, q, r = step - p, step + q, step + r


def solve(m, limit):
    total = 0
    for q in range(max(1, m // 2) + 1):
        for p in range(q + 1):
            for r in range(max(1, p + q), isqrt(p*p + q*q + m) + 1):
                if p + q + r > limit or gcd(p, q, r) != 1:
                    continue
                total += int(p > 0)
                for x in {p, -p}:
                    for y in {q, -q}:
                        if p == q and x > y:
                            continue
                        step = 2*(r - x - y)
                        if step > 0 and x + y + r + 3*step <= limit:
                            total += descendants(step + min(x, y), step + max(x, y),
                                                 step + r, limit)
    return total


if __name__ == "__main__":
    print(solve(100, 10**8))
