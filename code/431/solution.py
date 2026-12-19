from math import ceil, pi, radians, sin, sqrt, tan


def offsets(radius, angle, intervals=256):
    slope = tan(radians(angle))
    step = pi / (2 * intervals)
    nodes = [(sin(i*step)**2, 1 if i in (0, intervals) else 2 + 2*(i % 2))
             for i in range(intervals + 1)]

    def volume(x):
        total = 0.0
        for s, weight in nodes:
            u = radius*radius - x*x*s
            total += weight * sqrt(u) * (u + 3*x*x*(1-s))
        return 4 * slope * step * total / 9

    scale = radius**3 * slope
    for k in range(ceil(sqrt(2*pi*scale/3)), int(sqrt(32*scale/9)) + 1):
        lo, hi = 0, radius
        for _ in range(50):
            x = (lo + hi) / 2
            if volume(x) < k*k:
                lo = x
            else:
                hi = x
        yield (lo + hi) / 2


if __name__ == "__main__":
    print(f"{sum(offsets(6, 40)):.9f}")
