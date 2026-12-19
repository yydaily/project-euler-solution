from math import fsum, sqrt


def quadrant(first, count):
    x, previous = first, 0.0
    height = 1.0
    strips = []
    for _ in range(count):
        if x >= 1:
            return x, 0
        strips.append((x - previous) * height)
        y = sqrt((1 - x) * (1 + x))
        step = y * (x - previous) * (x + previous) / (x * (height + y))
        previous, x, height = x, x + step, y
    strips.append((1 - previous) * height)
    return x, fsum(strips)


def area(n):
    lo, hi = 0.0, 1.0
    for _ in range(60):
        mid = (lo + hi) / 2
        if quadrant(mid, n // 2)[0] < 1:
            lo = mid
        else:
            hi = mid
    return 4 * quadrant(lo, n // 2)[1]


if __name__ == "__main__":
    print(f"{area(400):.10f}")
