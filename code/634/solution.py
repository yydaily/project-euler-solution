from math import isqrt


def solve(n):
    root = isqrt(n)
    limit = int((n//4)**(1/3))
    while 4*(limit+1)**3 <= n:
        limit += 1
    while 4*limit**3 > n:
        limit -= 1
    mu = [1]*(limit+1)
    composite = bytearray(limit+1)
    total = 0
    for p in range(2, limit+1):
        if composite[p]:
            continue
        if p**3 <= root:
            total -= 1  # Exclude squares of prime cubes.
        for i in range(p, limit+1, p):
            composite[i] = 1
            mu[i] = -mu[i]
        for i in range(p*p, limit+1, p*p):
            mu[i] = 0

    for d in range(2, limit+1):
        if mu[d]:
            cube = d**3
            total += isqrt(n//cube)-1
            total -= mu[d]*(root//cube)
    return total


if __name__ == "__main__":
    print(solve(9*10**18))
