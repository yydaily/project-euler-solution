from math import isqrt


def root13(p):
    # Tonelli-Shanks, for odd primes with 13 a nonzero square.
    q, s = p-1, 0
    while q % 2 == 0:
        q //= 2
        s += 1
    r = pow(13, (q+1)//2, p)
    if s == 1:
        return r
    z = 2
    while pow(z, (p-1)//2, p) == 1:
        z += 1
    c, t = pow(z, q, p), pow(13, q, p)
    while t != 1:
        i, v = 0, t
        while v != 1:
            i += 1
            v = v*v % p
        b = pow(c, 1 << (s-i-1), p)
        r = r*b % p
        c = b*b % p
        t, s = t*c % p, i
    return r


def least(p):
    if p % 13 not in (1, 3, 4, 9, 10, 12):
        return 0
    r = root13(p)
    x = (3+r)*((p+1)//2) % p
    correction = -((x*x - 3*x - 1)//p) * pow(r, -1, p) % p
    x += p * correction
    return min(x, (3-x) % (p*p))


def solve(limit):
    prime = bytearray(b'\x01') * (limit+1)
    for i in range(2, isqrt(limit)+1):
        if prime[i]:
            prime[i*i::i] = bytes((limit-i*i)//i+1)
    return sum(least(p) for p in range(3, limit+1, 2) if prime[p])


if __name__ == "__main__":
    print(solve(10**7))
