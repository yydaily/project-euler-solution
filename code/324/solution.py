from struct import Struct

MOD = 100000007
STATES = 1 << 9


def transitions(mask, above=0):
    if mask == STATES - 1:
        yield above
        return
    bit = (mask + 1) & ~mask
    yield from transitions(mask | bit, above | bit)
    if not (bit & 0b100100100) and not (mask & (bit << 1)):
        yield from transitions(mask | bit | (bit << 1), above)
    if bit < 64 and not (mask & (bit << 3)):
        yield from transitions(mask | bit | (bit << 3), above)


def initial():
    edges = [list(transitions(i)) for i in range(STATES)]
    ways = [1] + [0] * (STATES - 1)
    terms = []
    for _ in range(2 * STATES):
        terms.append(ways[0])
        for _ in range(2):
            nxt = [0] * STATES
            for i, count in enumerate(ways):
                if count:
                    for j in edges[i]:
                        nxt[j] += count
            ways = [x % MOD for x in nxt]
    return terms


def recurrence(terms):
    # Berlekamp-Massey over the prime field. Coefficients start with 1.
    c, old = [1], [1]
    order, shift, last = 0, 1, 1
    for i in range(len(terms)):
        error = sum(v * terms[i - j] for j, v in enumerate(c)) % MOD
        if error:
            saved = c[:]
            factor = error * pow(last, -1, MOD) % MOD
            c.extend([0] * (len(old) + shift - len(c)))
            for j, v in enumerate(old):
                c[j + shift] = (c[j + shift] - factor * v) % MOD
            if 2 * order <= i:
                order = i + 1 - order
                old, last, shift = saved, error, 0
        shift += 1
    return [(-v) % MOD for v in c[1:]]


def multiply(a, b, coeff):
    d = len(coeff)
    # Every coefficient including reductions is below 37*(MOD-1)^2 < 2^64.
    slots = Struct(f'<{d}Q')
    left = int.from_bytes(slots.pack(*a), 'little')
    right = left if a is b else int.from_bytes(slots.pack(*b), 'little')
    rule = int.from_bytes(slots.pack(*reversed(coeff)), 'little')
    product = left * right
    mask = (1 << 64) - 1
    for i in range(2 * d - 2, d - 1, -1):
        value = ((product >> (64 * i)) & mask) % MOD
        product += (rule * value) << (64 * (i - d))
    low = product & ((1 << (64 * d)) - 1)
    return [v % MOD for v in slots.unpack(low.to_bytes(slots.size, 'little'))]


def solve(exponent):
    terms = initial()
    coeff = recurrence(terms)
    # The index in the even-height sequence is 5 * 10^(exponent-1).
    poly = [0] * len(coeff)
    poly[5] = 1
    for _ in range(exponent - 1):
        square = multiply(poly, poly, coeff)
        fourth = multiply(square, square, coeff)
        eighth = multiply(fourth, fourth, coeff)
        poly = multiply(eighth, square, coeff)
    return sum(a * b for a, b in zip(poly, terms)) % MOD


if __name__ == "__main__":
    print(solve(10000))
