from math import sqrt


def side(x, y):
    return 2 * (1 - x * y) / (sqrt((x - y) * (x - y) + 4) + x + y)


def smallest(x, y, left, below):
    s = side(x, y)
    if not left and not below:
        return s
    result = s
    if left:
        result = min(result, smallest(x + s, y, left - 1, below))
    if below:
        result = min(result, smallest(x, y + s, left, below - 1))
    return result


def rank(left, below):
    cutoff = smallest(1, 0, left, below)
    count = 0
    stack = [(1, 0)]
    while stack:
        x, y = stack.pop()
        s = side(x, y)
        if s < cutoff:
            continue
        count += 1
        # Visit the upper branch first so the long bottom row stays off the stack.
        stack.append((x + s, y))
        stack.append((x, y + s))
    return count


if __name__ == "__main__":
    print(rank(3, 3))
