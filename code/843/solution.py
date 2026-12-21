def bound(n):
    odd = n
    while odd % 2 == 0:
        odd //= 2
    if odd == 1:
        return 1
    power = 2
    while power % odd not in (1, odd-1):
        power *= 2
    return (power-1)*(n//odd)


def divisors(value):
    out = [1]
    p = 2
    while value > 1:
        if p*p > value:
            p = value
        old = out[:]
        power = 1
        while value % p == 0:
            value //= p
            power *= p
            out.extend(x*power for x in old)
        p += 1
    return sorted(out)


def fixed(n, steps):
    mask = (1 << n)-1
    v, shift = 1, 1
    while steps:
        if steps % 2:
            left = (v << shift) | (v >> (n-shift))
            right = (v >> shift) | (v << (n-shift))
            v = (left ^ right) & mask
        steps //= 2
        shift = 2*shift % n
    # Polynomial gcd over GF(2) gives the kernel dimension.
    a, b = (1 << n) | 1, v ^ 1
    while b:
        if a < b:
            a, b = b, a
        if b:
            a ^= b << (a.bit_length()-b.bit_length())
    return 1 << (a.bit_length()-1)


def solve(limit):
    periods = set()
    for n in range(3, limit+1):
        counts = {}
        for k in divisors(bound(n)):
            exact = fixed(n, k)-sum(v for d, v in counts.items() if k % d == 0)
            if exact:
                counts[k] = exact
                periods.add(k)
    return sum(periods)


if __name__ == "__main__":
    print(solve(100))
