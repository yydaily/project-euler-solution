from functools import cmp_to_key


def cross(a, b):
    return a[0] * b[1] - a[1] * b[0]


def compare(a, b):
    # Increasing angle, farthest first on each ray.
    return cross(b, a) or b[1] - a[1] or b[0] - a[0]


def solve(n):
    state = 290797

    def coordinate():
        nonlocal state
        state = state * state % 50515093
        return state % 2000 - 1000

    points = sorted({(coordinate(), coordinate()) for _ in range(n)}, key=lambda p: (p[1], p[0]))
    best = 0
    for start, (ox, oy) in enumerate(points):
        rays = sorted(((x - ox, y - oy) for x, y in points[start+1:]), key=cmp_to_key(compare))
        incoming = [[] for _ in rays]
        first = 0
        while first < len(rays):
            end = first + 1
            while end < len(rays) and cross(rays[first], rays[end]) == 0:
                end += 1
            # Process sources nearest first so incoming edges are in angular order.
            for i in range(end - 1, first - 1, -1):
                x, y = rays[i]
                previous = incoming[i] if i == end - 1 else []
                cursor = prefix = 0
                bx = by = 0
                for j in range(end, len(rays)):
                    u, v = rays[j]
                    dx, dy = u - x, v - y
                    if bx * dy < by * dx:
                        continue
                    bx, by = dx, dy
                    # Valid outgoing directions only turn left.
                    while cursor < len(previous):
                        a, b, score = previous[cursor]
                        if a * dy <= b * dx:
                            break
                        prefix = max(prefix, score)
                        cursor += 1
                    score = prefix + x * v - y * u
                    incoming[j].append((dx, dy, score))
                    best = max(best, score)
            first = end
    return best


if __name__ == "__main__":
    print(f"{solve(500) / 2:.1f}")
