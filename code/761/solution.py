from math import cos, hypot, pi, sin, sqrt, tan


def speed(n):
    angle = pi / n
    k = 1
    while tan_step(n, k + 1, angle) < 0:
        k += 1
    b = (n + k) * tan(angle)
    c = 1 - b / tan(k * angle)
    u = (b + sqrt(b*b - 4*c)) / 2
    return hypot(1, u)


def tan_step(n, k, angle):
    return sin(k*angle) - (n+k)*tan(angle)*cos(k*angle)


if __name__ == "__main__":
    print(f"{speed(6):.8f}")
