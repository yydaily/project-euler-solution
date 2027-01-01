from math import cos, fsum, pi, sin, tan


def endpoint(y, h):
    # y = tan(x)^2, h = (pi/p)^2.
    third = 2+y*(8+6*y)
    fifth = 16+y*(136+y*(240+120*y))
    return 1+y-h*(third/12-h*fifth/120)


def area(p, q):
    t = pi/p
    if p >= 100000 and 5*q <= 2*p:
        z = tan(q*t)
        start = endpoint(0, t*t)
        return (pi/2)*(endpoint(z*z, t*t) + (start if q % 2 else -start))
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
