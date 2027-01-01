from functools import lru_cache

MOD = 1000000007


def solve(n):
    if n % 2:
        return 0
    fac, inv, two = [[1]*(n+1) for _ in range(3)]
    for i in range(1, n+1):
        fac[i] = fac[i-1]*i % MOD
        two[i] = two[i-1]*2 % MOD
    inv[n] = pow(fac[n], -1, MOD)
    for i in range(n, 0, -1):
        inv[i-1] = inv[i]*i % MOD

    def coeff(a, b, c):
        if min(a, b, c) < 0 or not (a%2 == b%2 == c%2):
            return 0
        return sorted_coeff(*sorted((a, b, c)))

    @lru_cache(maxsize=512)
    def sorted_coeff(a, b, c):
        total = 0
        for k in range(a%2, a+1, 2):
            x, y, z = (a-k)//2, (b-k)//2, (c-k)//2
            total += fac[x+y+z+k]*two[k]*inv[k]*inv[x]*inv[y]*inv[z]
        return total % MOD

    def count(bits, a, b, c):
        if not bits:
            return (coeff(a,b,c) + coeff(a-1,b,c) + coeff(a,b,c-1)
                    + coeff(a-1,b-1,c) + coeff(a,b-1,c-1) - coeff(a,b-2,c))
        t = bits & -bits
        bits -= t
        return (count(bits, a, b+t, c+t) + count(bits, a+t, b, c+t)
                + count(bits, a+t, b+t, c))

    return count(n//2, 0, 0, 0)*(two[n]-1)*((MOD+1)//2) % MOD


if __name__ == "__main__":
    print(solve(100000))
