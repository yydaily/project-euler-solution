from math import isqrt


def cube_root(n):
    x = int(n**(1/3))
    while (x+1)**3 <= n:
        x += 1
    while x**3 > n:
        x -= 1
    return x


def pairs(n):
    # At least one coordinate is at most the fifth root of n.
    total = 0
    i = 2
    while i**5 <= n:
        total += isqrt(n//i**3) + cube_root(n//(i*i)) - 2
        i += 1
    return total - (i-2)**2


def solve(n):
    limit = cube_root(isqrt(n))
    mu = [1]*(limit+1)
    composite = bytearray(limit+1)
    total = 0
    for p in range(2, limit+1):
        if composite[p]:
            continue
        total -= 1  # Exclude squares of prime cubes.
        for i in range(p, limit+1, p):
            composite[i] = 1
            mu[i] = -mu[i]
        for i in range(p*p, limit+1, p*p):
            mu[i] = 0

    for k in range(1, limit+1):
        if mu[k]:
            # The remaining t=1 term cancels the cube-multiple count up to one.
            total += mu[k]*(pairs(n//k**6) - (k > 1))
    return total


if __name__ == "__main__":
    print(solve(9*10**18))
