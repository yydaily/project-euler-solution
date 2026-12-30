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
        r = (sqrt(5)-1)/2
        u, v = b-r*(b-a), a+r*(b-a)
        fu, fv = f(u), f(v)
        for _ in range(64):
            if fu < fv:
                a, u, fu = u, v, fv
                v = a+r*(b-a)
                fv = f(v)
            else:
                b, v, fv = v, u, fu
                u = b-r*(b-a)
                fu = f(u)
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
