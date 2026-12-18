A = 7500**2
B = A - 5000**2


def inside_outer(x, y):
    # Fill in the ellipse so the outer boundary is monotone.
    trace = x * x + y * y - A - B
    det = B * x * x + A * y * y - A * B
    return trace <= 0 or trace * trace < 4 * det


def solve():
    outer = 3 * 7500
    inner = 7500
    total = 0
    for x in range(outer + 1):
        while outer >= 0 and not inside_outer(x, outer):
            outer -= 1
        if outer < 0:
            break
        while inner >= 0 and B * x * x + A * inner * inner > A * B:
            inner -= 1
        height = 2 * outer + 1 - max(0, 2 * inner + 1)
        total += height if x == 0 else 2 * height
    return total


if __name__ == "__main__":
    print(solve())
