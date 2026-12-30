from math import log, radians, sin


def count():
    tolerance = 1e-13
    # log(sin(a) / sin(s-a)) for a triangle with base angles a and s-a.
    logs = [0.0] + [log(sin(radians(min(a, 180 - a)))) for a in range(1, 180)]
    total = 0
    for t in range(2, 91):
        u = 180 - t
        left = [logs[a] - logs[u - a] for a in range(1, u)]
        right = [logs[b] - logs[t - b] for b in range(1, t)]
        values = sorted(x + y for x in left for y in right)

        # Count fixed labelings under the identity and half-turn.
        fixed = start = 0
        for i, value in enumerate(values):
            while value - values[start] > tolerance:
                start += 1
            fixed += 1 + 2 * (i - start)
            if abs(2 * value) <= tolerance:
                fixed += 1

        # Two reflections are possible for even t. Right angles allow four more symmetries.
        if t % 2 == 0:
            fixed += (u - 1) + (t - 1)
        if t == 90:
            fixed += 2 + 2 * len(values)
            total += fixed // 8
        else:
            total += fixed // 4
    return total


if __name__ == "__main__":
    print(count())
