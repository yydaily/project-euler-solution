from math import fsum, hypot, pi, sqrt


def error(n):
    v = 2 - sqrt((22 - 5*pi) / 3)

    def speed(t):
        u = 1 - t
        a = 2 * (1 - v) * t * u
        return 3 * hypot(a + v*t*t, a + v*u*u)

    # Composite Simpson rule with n even subintervals.
    interior = fsum((4 if i % 2 else 2) * speed(i/n) for i in range(1, n))
    length = (6*v + interior) / (3*n)
    return 100 * (length - pi/2) / (pi/2)


if __name__ == "__main__":
    print(f"{error(1024):.10f}")
