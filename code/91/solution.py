from math import gcd


def count_triangles(n):
    total = 3 * n * n  # Right angle at the origin or on one of the axes.
    for x in range(1, n + 1):
        for y in range(1, n + 1):
            g = gcd(x, y)
            dx, dy = y // g, x // g
            # Count steps to the upper left. Reflection covers the lower right.
            total += 2 * min(x // dx, (n - y) // dy)
    return total


if __name__ == "__main__":
    print(count_triangles(50))
