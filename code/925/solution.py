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

    def visit(r, place, left, reverse, scale, leading):
        square = r*r
        if left == 0:
            x = square * scale
            return delta(x, len(str(x))) % MOD
        step = 2 * (r % 5)
        period = 1 if step == 0 else 5
        count = 10**(left - 1) * (10 // period)
        high, suffix = divmod(square, place)
        high %= 10
        subtotal = 0
        for d in range(period):
            if high >= leading:
                for y in range(r + d*place, 10*place, period*place):
                    subtotal += visit(y, place * 10, left - 1, reverse*10 + high, scale, high)
            else:
                # Locate the replacement digit and its place in the reversed suffix.
                z, offset = suffix, place // 10
                while z % 10 <= high:
                    z //= 10
                    offset //= 10
                diff = (z % 10 - high) * (place*scale - offset) + reverse - suffix*scale
                subtotal += count * diff
                if d == 0 and square < place:
                    subtotal -= diff + suffix*scale
            high = (high + step) % 10
        return subtotal % MOD

    for t in range(k):
        for r in range(1, 10):
            total += visit(r, 10, k - t - 1, r*r % 10, 10**(2*t), r*r % 10)
    return total % MOD


if __name__ == "__main__":
    print(solve(16))
