from math import isqrt


def solve(n):
    limit = n // 2
    prime = bytearray(b'\x01') * (limit+1)
    mu = [1] * (limit+1)
    for p in range(2, limit+1):
        if prime[p]:
            prime[p+p::p] = bytes(limit//p-1)
            for i in range(p, limit+1, p):
                mu[i] = -mu[i]
            if p <= isqrt(limit):
                mu[p*p::p*p] = [0] * (limit//(p*p))

    last = half = 0
    h = h2 = a = a2 = total = 0.0
    for d in range(limit, 0, -1):
        if not mu[d]:
            continue
        t = n // d
        while last < t:
            last += 1
            u = 1 / last
            h += u
            h2 += u*u
        while half < t//2:
            half += 1
            u = 1 / half
            a += u
            a2 += u*u
        total += mu[d] * ((h*h - h2 + n*a2)/2 - d*a) / (d*d)
    return total


if __name__ == "__main__":
    print(f"{solve(10**7):.4f}")
