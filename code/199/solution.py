from math import sqrt


def fill(a, b, c, opposite, depth):
    # The two curvatures tangent to a, b and c sum to 2*(a+b+c).
    k = 2 * (a + b + c) - opposite
    area = 1 / (k * k)
    if depth == 1:
        return area
    first = fill(a, b, k, c, depth - 1)
    if a == b == c:
        return area + 3 * first
    second = fill(a, c, k, b, depth - 1)
    if a == b:
        return area + first + 2 * second
    return area + first + second + fill(b, c, k, a, depth - 1)


def uncovered(depth):
    outer = 3 - 2 * sqrt(3)
    centre = fill(1, 1, 1, outer, depth)
    edge = fill(1, 1, outer, 1, depth)
    return 1 - (3 + centre + 3 * edge) * outer**2


if __name__ == "__main__":
    print(f"{uncovered(10):.8f}")
