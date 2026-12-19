from math import cos, pi, sin, sqrt


def width(points, angle):
    c, s = cos(angle), sin(angle)
    rotated = [(c*x-s*y, s*x+c*y) for x, y in points]
    right = max(x for x, y in rotated)
    top = min(y for x, y in rotated)
    gaps = [(right-x, y-top) for x, y in rotated]
    best = max(min(u, v) for u, v in gaps)
    for i, (u, v) in enumerate(gaps):
        a, b = gaps[i-1]
        if (u-v)*(a-b) < 0:
            best = max(best, (u*b-v*a)/(u-v-a+b))
    return best


def maximize(f, lo, hi, parts):
    # Locate local peaks before refining each bracket.
    step = (hi-lo)/parts
    values = [f(lo+i*step) for i in range(parts+1)]
    best = max(values)
    for i in range(1, parts):
        if values[i] < max(values[i-1], values[i+1]):
            continue
        a, b = lo+(i-1)*step, lo+(i+1)*step
        for _ in range(75):
            u, v = (2*a+b)/3, (a+2*b)/3
            if f(u) < f(v):
                a = u
            else:
                b = v
        best = max(best, f((a+b)/2))
    return best


def area(a):
    h = sqrt(1-(a-0.5)**2)
    v = sqrt(1-a*a)
    points = [(-a, h), (-0.5, 0), (0.5, 0), (a, h), (0, h-v)]
    w = max(h, maximize(lambda t: width(points, t), 0, pi/4, 90))
    return ((a+0.5)*h-a*v)/(w*w)


if __name__ == "__main__":
    print(f"{maximize(area, 0.75, 1, 100):.10f}")
