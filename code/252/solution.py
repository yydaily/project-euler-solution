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
        for i, (x, y) in enumerate(rays):
            # A diagonal through another point would put it inside the polygon.
            nearest = i + 1 == len(rays) or cross(rays[i], rays[i+1]) != 0
            previous = incoming[i] if nearest else []
            bx = by = 0
            for j in range(i + 1, len(rays)):
                u, v = rays[j]
                area = x * v - y * u
                dx, dy = u - x, v - y
                # A previous direction strictly to the left blocks this triangle.
                if area == 0 or bx * dy < by * dx:
                    continue
                bx, by = dx, dy
                prefix = 0
                for a, b, score in previous:
                    if a * dy > b * dx and score > prefix:
                        prefix = score
                score = prefix + area
                incoming[j].append((dx, dy, score))
                best = max(best, score)
    return best


if __name__ == "__main__":
    print(f"{solve(500) / 2:.1f}")
