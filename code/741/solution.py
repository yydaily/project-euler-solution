from numba import njit

MOD = 1_000_000_007
HALF = (MOD + 1) // 2


@njit
def solve(n):
    f0, f1 = 0, 1
    d0, d1, d2, d3 = 0, 0, 0, 1
    for i in range(1, n + 1):
        j = i - 1
        square = j*j % MOD
        f = (j*f1 + square*f0 % MOD * HALF) % MOD * i % MOD
        term = (j-1)*(j-2) // 2 % MOD * d0 % MOD
        d = j * (2*d3 - (j-2)*d2 % MOD - term) % MOD
        f0, f1 = f1, f
        d0, d1, d2, d3 = d1, d2, d3, d

    odd = n % 2
    h0, h1 = 0, 1
    q0, q1, q2 = 0, 0, 1
    mirror = 1
    for i in range(1, n//2 + 1):
        j = i - 1
        h = ((4*j+1+4*odd)*h1 + 4*j*j % MOD * h0) % MOD * i % MOD
        q = ((2*j+1)*q2 - j*q1 + 2*j*(j-1) % MOD * q0) % MOD
        h0, h1 = h1, h
        q0, q1, q2 = q1, q2, q
        mirror = mirror * ((2*i-1)*i % MOD) % MOD

    extra = 2*(n//2)**2 % MOD * h0 if odd else h1 + 2*q2 + 2*mirror
    return (f1 + 2*d3 + extra) % MOD * 125000001 % MOD


if __name__ == "__main__":
    print((solve(7**7) + solve(8**8)) % MOD)
