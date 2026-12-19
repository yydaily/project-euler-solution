MOD = 10**9 + 7
EMPTY = (0, 1, 0, 0, 0, 0, 0)


def concat(a, b):
    # Length, power of ten, value, sum of powers, prefixes, suffixes, substrings.
    l, p, v, g, pre, suf, total = a
    m, q, w, h, front, back, other = b
    return ((l+m) % MOD, p*q % MOD, (v*q+w) % MOD, (g+p*h) % MOD,
            (pre+front+v*h) % MOD, (suf*q+l*w+back) % MOD,
            (total+other+suf*h+l*front) % MOD)


def prime_block(n):
    limit = 16*n + 100
    sieve = bytearray([1]) * limit
    for p in range(2, int(limit**0.5)+1):
        if sieve[p]:
            sieve[p*p::p] = bytes((limit-1-p*p)//p+1)
    length, power, value, geom, pre, suf, total = EMPTY
    for p in range(2, limit):
        if not sieve[p]:
            continue
        for c in str(p):
            d = ord(c) - 48
            length += 1
            power = power*10 % MOD
            value = (10*value+d) % MOD
            geom = (geom + power) % MOD
            pre = (pre+value) % MOD
            suf = (10*suf+length*d) % MOD
            total = (total+suf) % MOD
        n -= 1
        if not n:
            return length, power, value, geom, pre, suf, total
    raise ValueError("prime bound")


def solve(n, k):
    block, result = prime_block(n), EMPTY
    while k:
        if k & 1:
            result = concat(result, block)
        block = concat(block, block)
        k >>= 1
    return result[-1]


if __name__ == "__main__":
    print(solve(10**6, 10**12))
