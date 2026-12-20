from math import log, pi

GAMMA = 0.5772156649015328606


def expected(n):
    if n < 1000:
        h = sum(1 / k for k in range(1, n + 1))
        h2 = sum(1 / (k*k) for k in range(1, n + 1))
    else:
        x = 1 / n
        h = log(n) + GAMMA + x/2 - x*x/12
        h2 = pi*pi/6 - x + x*x/2 - x**3/6
    return n * (h*h + h2) / 2


if __name__ == "__main__":
    print(round(expected(10**8)))
