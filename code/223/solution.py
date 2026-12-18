from math import isqrt


def count(w, x, y, limit):
    # Sides are w+x, w+y, w+x+y, with 0 <= x <= y.
    total = 0
    while True:
        perimeter = 3 * w + 2 * (x + y)
        if perimeter > limit:
            return total
        total += 1
        if perimeter + 4 * w + 10 * x > limit:
            return total
        if perimeter + 4 * w + 10 * y > limit:
            # Only the first branch can fit, now and at every later step.
            remaining = limit - perimeter
            b = 4 * w + 6 * x
            if x == 0:
                return total + remaining // b
            return total + (isqrt(b * b + 16 * x * remaining) - b) // (8 * x)

        if x != y:
            total += count(w + 2 * y, y, x + 2 * (w + y), limit)
        if 6 * perimeter - w <= limit:
            total += count(perimeter, perimeter - w - y, perimeter - w - x, limit)
        # Follow the first branch iteratively to avoid deep recursion.
        w, y = w + 2 * x, y + 2 * (w + x)


def solve(limit):
    return count(1, 0, 0, limit) + count(1, 0, 1, limit)


if __name__ == "__main__":
    print(solve(25_000_000))
