from math import comb, fsum, log

GAMMA = 0.57721566490153286


def harmonic(n):
    if n < 10000:
        return fsum(1/i for i in range(1, n+1))
    return log(n) + GAMMA + 0.5/n - 1/(12*n*n)


def solve(n, k):
    return comb(n+k, k) * (harmonic(n+k) - harmonic(k))


if __name__ == "__main__":
    print(f"{solve(10**14, 20):.9e}".replace("e+", "e"))
