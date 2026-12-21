from math import log, sqrt


def solve(n):
    r = sqrt(3)-2
    c = 1/(1-r)
    cut = min(n, 4096)
    total = 0.0
    power = r
    for i in range(2, cut+1):
        power *= r
        u = r*r + power*power
        v = r*(1+power*power)
        d = v-u
        total += (d+power*(1+r*r))/(i*d-v)
    if n > cut:
        a, b = cut-c, n-c
        total += log(b/a) + (1/b-1/a)/2 + (1/a**2-1/b**2)/12
    return total


if __name__ == "__main__":
    print(f"{solve(10**14):.8f}")
