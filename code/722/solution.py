from math import factorial, fsum, log1p


def solve():
    t = -log1p(-2.0**-25)
    zeta = fsum(1 / j**16 for j in range(1, 33))
    return factorial(15) * zeta / t**16


if __name__ == "__main__":
    print(f"{solve():.12e}".replace("e+", "e"))
