from math import log, radians, sin


def canonical(t, a, b, c, d):
    u = 180 - t
    angles = (a, b, c, d)
    mirror = (u - a, t - d, u - c, t - b)
    # An odd rotation preserves the chosen intersection angle only at 90 degrees.
    for shift in range(0, 4, 1 if t == 90 else 2):
        for order in (angles, mirror):
            if order[shift:] + order[:shift] < angles:
                return False
    return True


def count():
    tolerance = 1e-13
    # log(sin(a) / sin(s-a)) for a triangle with base angles a and s-a.
    logs = [0.0] + [log(sin(radians(min(a, 180 - a)))) for a in range(1, 180)]
    total = 0
    for t in range(2, 91):
        u = 180 - t
        left = [logs[a] - logs[u - a] for a in range(1, u)]
        right = [logs[b] - logs[t - b] for b in range(1, t)]
        pairs = sorted((x + y, a, b) for a, x in enumerate(left, 1)
                       for b, y in enumerate(right, 1))

        # Both paths from A to C must give the same log(OC/OA).
        start = 0
        for value, a, b in pairs:
            while value - pairs[start][0] > tolerance:
                start += 1
            j = start
            while j < len(pairs) and pairs[j][0] - value <= tolerance:
                _, x, y = pairs[j]
                if canonical(t, a, b, u - x, t - y):
                    total += 1
                j += 1
    return total


if __name__ == "__main__":
    print(count())
