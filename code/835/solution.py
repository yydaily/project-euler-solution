from math import log, sqrt

MOD = 1234567891


def mul(a, b):
    x, y = a
    u, v = b
    return (x*u+2*y*v) % MOD, (x*v+y*u) % MOD


def power(a, e):
    result = (1, 0)
    while e:
        if e % 2:
            result = mul(result, a)
        a = mul(a, a)
        e //= 2
    return result


def solve(digits):
    # Bound is 10**digits for an even exponent >= 2.
    m = (pow(10, digits//2, MOD)*pow(2, -1, MOD)-1) % MOD
    first = m*(4*m*m+15*m+17)*pow(3, -1, MOD)
    root = sqrt(2)
    j = int((digits*log(10)-log((4+3*root)/4))/log(3+2*root))
    x, y = power((1, 1), 2*j+1)
    second = (2*x+3*y-5)*pow(2, -1, MOD)
    return (first+second-12) % MOD


if __name__ == "__main__":
    print(solve(10000000000))
