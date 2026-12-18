from math import isqrt


def solve(r):
    # For r divisible by 8, the circle with diameter OC has center (h, h).
    h = r // 8
    limit = 2 * h * h - 1
    # Count one open octant, then add axes, diagonals and the center.
    octant = sum(isqrt(limit - x * x) - x for x in range(1, h))
    disk = 8 * octant + 4 * isqrt(limit) + 4 * (h - 1) + 1

    at_o = r * r
    at_c = r * r // 2
    at_b = disk - (2 * h - 1)  # Exclude points on the open segment OC.
    return at_o + at_c + at_b


if __name__ == "__main__":
    print(solve(10**9))
