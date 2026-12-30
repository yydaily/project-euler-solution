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
    sieve = bytearray([1]) * (limit//2)
    for p in range(3, int(limit**0.5)+1, 2):
        if sieve[p//2]:
            sieve[p*p//2::p] = bytes((len(sieve)-1-p*p//2)//p+1)

    # Short leading blocks and four-digit trailing blocks with leading zeros.
    digits = [(1, 10, i, 10, i, i, i) for i in range(10)]
    short = [EMPTY]
    for i in range(1, min(limit, max(10000, (limit+9999)//10000))):
        short.append(concat(short[i//10], digits[i%10]))
    padded = [EMPTY]
    if limit > 10000:
        for _ in range(4):
            padded = [concat(x, d) for x in padded for d in digits]

    state = EMPTY
    p, index = 2, 0
    while p < limit:
        if p < 10000:
            state = concat(state, short[p])
        else:
            head, tail = divmod(p, 10000)
            state = concat(concat(state, short[head]), padded[tail])
        n -= 1
        if not n:
            return state
        index = sieve.find(1, index+1)
        if index < 0:
            break
        p = 2*index+1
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
