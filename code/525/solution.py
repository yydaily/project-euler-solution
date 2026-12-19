from math import cos, fsum, pi, sin, sqrt


def length(a, b, steps=512):
    step = 2*pi / steps

    def speed(t):
        c, s = cos(t), sin(t)
        radius = sqrt((a*c)**2 + (b*s)**2)
        return a*b*radius / ((a*s)**2 + (b*c)**2)

    return step * fsum(speed(i*step) for i in range(steps))


if __name__ == "__main__":
    print(f"{length(1, 4)+length(3, 4):.8f}")
