from math import floor, log, sqrt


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
    limit = 1 / (cutoff * cutoff)
    count = 0
    stack = [(1, 0)]
    while stack:
        x, y = stack.pop()
        s = side(x, y)
        if s < cutoff:
            continue
        # Past this point on the bottom row, no upper branch can qualify.
        if y == 0 and x * x * x * cutoff >= 1:
            a = x * x
            estimate = (limit - a) / 2 + log(limit / a) / 4
            margin = 1e-10 * (1 + estimate)
            if floor(estimate - 1 / (4 * a) - margin) == floor(estimate + margin):
                count += floor(estimate)
                continue
        count += 1
        # Visit the upper branch first so the long bottom row stays off the stack.
        stack.append((x + s, y))
        stack.append((x, y + s))
    return count


if __name__ == "__main__":
    print(rank(3, 3))
