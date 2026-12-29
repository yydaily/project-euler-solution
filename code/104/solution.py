def pandigital(n):
    mask = 0
    while n:
        n, digit = divmod(n, 10)
        bit = 1 << digit
        if mask & bit:
            return False
        mask |= bit
    return mask == 0x3FE


def leading(lo, hi):
    while hi >= 10**9:
        lo //= 10
        hi //= 10
    if lo != hi:
        raise ArithmeticError("Ambiguous leading digits")
    return lo


def solve():
    prev = tail = 1
    prev_lo = lo = prev_hi = hi = 1
    n = 2
    while True:
        n += 1
        prev, tail = tail, (prev + tail) % 10**9
        prev_lo, lo = lo, prev_lo + lo
        prev_hi, hi = hi, prev_hi + hi
        # Keep both consecutive terms on the same decimal scale.
        if hi >= 10**18:
            prev_lo, lo = prev_lo // 10, lo // 10
            prev_hi, hi = (prev_hi + 9) // 10, (hi + 9) // 10
        if tail % 9 == 0 and pandigital(tail) and pandigital(leading(lo, hi)):
            return n


if __name__ == "__main__":
    print(solve())
