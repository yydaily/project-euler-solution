from functools import lru_cache

UNIT = 2048
ZERO = (0,)*10


def unpack(key):
    f, parity, code = -(key >> 46), key & 1, (key >> 1) & ((1 << 45)-1)
    counts = tuple(code >> (5*i) & 31 for i in range(10))
    return f, parity, tuple(sum(counts[i:]) for i in range(10))


@lru_cache(None)
def ge(x, y):
    f, p, a = x
    g, q, b = y
    if f != g:
        return f > g
    if p == q:
        return a >= b
    if a <= b:
        return False
    # Right can play a positive up-power and cancel the star.
    h = tuple(i-j for i, j in zip(a, b))
    return all(h > (1,)*(i+1) + (0,)*(9-i)
               for i, c in enumerate(h) if c > 0)


def options(value, left):
    f, p, a = value
    if f % UNIT or (f > 0 if left else f < 0):
        step = min(UNIT, f & -f)
        yield (f-step if left else f+step), p, a
    if p:
        yield f, 0, a
    for i, c in enumerate(a):
        if not c:
            continue
        h = list(a)
        if left == (c > 0):
            h[i] += -1 if left else 1
            yield f, p, tuple(h)
        else:
            for j in range(i+1):
                h[j] += 1 if left else -1
            yield f, 1-p, tuple(h)


def verify(values):
    table = [unpack(v) for v in values]
    for n, candidate in enumerate(table[1:], 1):
        left, right = set(), set()
        t = 1
        while t <= n:
            r = n//t % 3
            child = table[n//(3*t)*t + n%t]
            if r != 1:
                left.add(child)
            if r != 0:
                right.add(child)
            t *= 3

        @lru_cache(None)
        def compare(x, above):
            if above:
                if any(ge(x, r) for r in right):
                    return False
            elif any(ge(l, x) for l in left):
                return False
            return not any(compare(y, not above) for y in options(x, above))

        assert compare(candidate, True) and compare(candidate, False), (n, candidate, left, right)
        compare.cache_clear()
    print("Verified", len(table)-1, "single numbers")


if __name__ == "__main__":
    from solution import values
    verify(values(100000))
