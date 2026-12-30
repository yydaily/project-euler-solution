from math import isqrt


def count(w, x, y, limit):
    # Sides are w+x, w+y, w+x+y, with 0 <= x <= y.
    p = 3 * w + 2 * (x + y)
    if p > limit:
        return 0
    return visit(w, x, y, p, limit)


def visit(w, x, y, p, limit):
    total = 0
    while True:
        total += 1
        p1 = p + 4 * w + 10 * x
        if p1 > limit:
            return total
        p2 = p1 + 10 * (y - x)
        if p2 > limit:
            # Only the first branch can fit, now and at every later step.
            if p1 + 4 * w + 18 * x > limit:
                return total + 1
            remaining = limit - p
            b = 4 * w + 6 * x
            if x == 0:
                return total + remaining // b
            return total + (isqrt(b * b + 16 * x * remaining) - b) // (8 * x)

        # If the cheapest grandchild cannot fit, count the child directly.
        if x != y:
            if p2 + 4 * w + 18 * y > limit:
                total += 1
            else:
                total += visit(w + 2 * y, y, x + 2 * (w + y), p2, limit)
        p3 = 6 * p - w
        if p3 <= limit:
            if p3 + 4 * p + 10 * (p - w - y) > limit:
                total += 1
            else:
                total += visit(p, p - w - y, p - w - x, p3, limit)
        # Follow the first branch iteratively to avoid deep recursion.
        p, w, y = p1, w + 2 * x, y + 2 * (w + x)


def solve(limit):
    return count(1, 0, 0, limit) + count(1, 0, 1, limit)


if __name__ == "__main__":
    print(solve(25_000_000))
