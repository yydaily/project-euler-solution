from math import cos, fsum, pi, sin, tan


def area(p, q):
    t = pi/p
    scale = 2*sin(t)**2
    pairs = fsum(tan((k-1)*t)/(cos(k*t)*cos((k-2)*t))
                 for k in range(q, 1, -2))
    return p*(scale*pairs + (tan(t) if q % 2 else 0))


def solve():
    a, b = 1, 2
    areas = []
    for _ in range(3, 35):
        areas.append(area(a+b, a))
        a, b = b, a+b
    return f"{fsum(areas):.10f}"


if __name__ == "__main__":
    print(solve())
