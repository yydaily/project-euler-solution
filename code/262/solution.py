from math import cos, exp, hypot, pi, sin


def base(x, y):
    return 5000 - 0.005 * (x*x + x*y + y*y) + 12.5 * (x+y)


def height(x, y):
    # Outer branch, extended across the ridge to give a convex obstacle.
    q = ((x-750)**2 + (y-750)**2) * 1e-6 - 0.425
    return base(x, y) * exp(-q)


def gradient(x, y):
    # Gradient divided by the positive exponential factor.
    p = base(x, y)
    return (12.5 - 0.005*(2*x+y) - 2e-6*(x-750)*p,
            12.5 - 0.005*(2*y+x) - 2e-6*(y-750)*p)


def solve(steps):
    lo, hi = 0, 1600
    for _ in range(60):
        mid = (lo + hi) / 2
        if gradient(mid, 0)[0] > 0:
            lo = mid
        else:
            hi = mid
    level = height(lo, 0)

    def boundary(angle):
        dx, dy = cos(angle), sin(angle)
        lo, hi = 0, 1600
        for _ in range(45):
            r = (lo + hi) / 2
            if height(750 + r*dx, 750 + r*dy) > level:
                lo = r
            else:
                hi = r
        return 750 + lo*dx, 750 + lo*dy

    def tangent(endpoint):
        lo, hi = -3*pi/4, pi/4
        for _ in range(55):
            angle = (lo + hi) / 2
            x, y = boundary(angle)
            gx, gy = gradient(x, y)
            dot = (endpoint-x)*gx + (endpoint-y)*gy
            if (dot < 0) == (endpoint == 200):
                lo = angle
            else:
                hi = angle
        return lo

    start, end = tangent(200), tangent(1400)
    x, y = boundary(start)
    length = hypot(x-200, y-200)
    for i in range(1, steps + 1):
        # Two half chords remove the leading error of a full chord.
        a, b = boundary(start + (end-start)*(i-0.5)/steps)
        u, v = boundary(start + (end-start)*i/steps)
        halves = hypot(x-a, y-b) + hypot(a-u, b-v)
        length += (4 * halves - hypot(x-u, y-v)) / 3
        x, y = u, v
    return length + hypot(x-1400, y-1400)


if __name__ == "__main__":
    print(f"{solve(128):.3f}")
