from functools import lru_cache

MOD = 10**9 + 7


def delta(x, width):
    digits = list(str(x).zfill(width))
    i = width - 2
    while i >= 0 and digits[i] >= digits[i+1]:
        i -= 1
    if i < 0:
        return -x
    j = width - 1
    while digits[j] <= digits[i]:
        j -= 1
    digits[i], digits[j] = digits[j], digits[i]
    digits[i+1:] = reversed(digits[i+1:])
    return int("".join(digits)) - x


def solve(k):
    limit = 10**k
    total = limit * (limit - 1) * (2 * limit - 1) // 6

    @lru_cache(None)
    def change(suffix, width):
        return delta(suffix, width) % MOD

    def visit(r, place, left, zeros, scale, leading):
        if left == 0:
            x = r * r * scale
            return delta(x, len(str(x))) % MOD
        count = 10**(left - 1)
        subtotal = 0
        for y in range(r, 10 * place, place):
            square = y*y
            high = square // place % 10
            if high >= leading:
                subtotal += visit(y, place * 10, left - 1, zeros, scale, high)
            else:
                tail = square % (10 * place) * scale
                diff = change(tail, k - left + 1 + zeros)
                subtotal += count * diff
                if square < place:
                    # One completion has no actual digit at the padded pivot.
                    subtotal -= diff + tail
        return subtotal % MOD

    for t in range(k):
        for r in range(1, 10):
            total += visit(r, 10, k - t - 1, t, 10**(2*t), r*r % 10)
    return total % MOD


if __name__ == "__main__":
    print(solve(16))
