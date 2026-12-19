from math import comb, gcd, isqrt

MOD = 10**9+7


def phi(x):
    value, p = x, 2
    while p*p <= x:
        if x % p == 0:
            value -= value//p
            while x % p == 0:
                x //= p
        p += 1
    return value-value//x if x > 1 else value


def types(n):
    for i in range(1, isqrt(n)+1):
        if n % i == 0:
            for length in {i, n//i}:
                yield phi(length), [(length, n//length)]
    if n % 2:
        yield n, [(1, 1), (2, n//2)]
    else:
        yield n//2, [(1, 2), (2, n//2-1)]
        yield n//2, [(2, n//2)]


def patterns(m, a, b):
    left, right = list(types(a)), list(types(b))
    total = 0
    for x, rows in left:
        for y, cols in right:
            cycles = sum(u*v*gcd(r, c) for r, u in rows for c, v in cols)
            onto = sum((-1)**(m-i)*comb(m, i)*pow(i, cycles, MOD)
                       for i in range(1, m+1))
            total += x*y*onto
    return total*pow(4*a*b, -1, MOD) % MOD


if __name__ == "__main__":
    a, b, total = 2, 3, 0
    for i in range(4, 41):
        total += patterns(i, a, b)
        a, b = b, a+b
    print(total % MOD)
