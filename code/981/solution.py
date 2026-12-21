from array import array
from itertools import product

MOD = 888888883


def solve(limit):
    n = 3*limit**3
    fact = array('I', [1])*(n+1)
    for i in range(1, n+1):
        fact[i] = fact[i-1]*i % MOD
    inv = array('I', [1])*(n+1)
    inv[n] = pow(fact[n], -1, MOD)
    for i in range(n, 0, -1):
        inv[i-1] = inv[i]*i % MOD

    def multinomial(a, b, c):
        return fact[a+b+c]*inv[a] % MOD * inv[b] % MOD * inv[c] % MOD

    total = 0
    for parity in (0, 1):
        cubes = [i**3 for i in range(parity, limit, 2)]
        for a, b, c in product(cubes, repeat=3):
            total += multinomial(a, b, c)
            if not parity:  # Even cubes are divisible by eight.
                total += multinomial(a//2, b//2, c//2)
    return total % MOD * ((MOD+1)//2) % MOD


if __name__ == "__main__":
    print(solve(88))
