from math import asin, sqrt


def radius(x):
    return sqrt(x * (0.5 - x))


def arc(x):
    # Integral of the circle's vertical half-height from 1/4 to x.
    return (x - 0.25) * radius(x) / 2 + asin(4 * x - 1) / 32


def area(a, b, left, right):
    width = b - a
    # The two starting intervals lie on opposite sides of the circle's centre.
    low, high = sorted((radius(a), radius(b)))
    bottom = min(left, right)
    top = max(left, right) + width
    if top <= 0.5 - high:
        return 0.0
    if bottom >= 0.5 + high:
        return 2 * (arc(b) - arc(a))
    if bottom >= 0.5 - low and top <= 0.5 + low:
        # The curve is a chord plus a scaled copy of the entire curve.
        return width * (left + right + width - 1) / 2 + arc(b) - arc(a)
    if width <= 2**-36:
        return 0.0
    mid = (a + b) / 2
    height = (left + right + width) / 2
    return area(a, mid, left, height) + area(mid, b, height, right)


if __name__ == "__main__":
    print(f"{area(0, 0.25, 0, 0.5) + area(0.25, 0.5, 0.5, 0.5):.8f}")
