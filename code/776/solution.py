from fractions import Fraction
from decimal import Decimal, localcontext


def solve(n):
    # Prefixes strictly smaller than the corresponding prefix of n.
    count, value = [0], [0]
    prefix = digit_sum = 0
    for limit in map(int, str(n)):
        c = [0]*(len(count)+9)
        v = [0]*len(c)
        for s, ways in enumerate(count):
            for d in range(10):
                c[s+d] += ways
                v[s+d] += 10*value[s] + d*ways
        for d in range(limit):
            c[digit_sum+d] += 1
            v[digit_sum+d] += 10*prefix+d
        prefix = 10*prefix+limit
        digit_sum += limit
        count, value = c, v
    value[digit_sum] += n
    return sum(Fraction(value[s], s) for s in range(1, len(value)))


if __name__ == "__main__":
    x = solve(1234567890123456789)
    with localcontext() as ctx:
        ctx.prec = 50
        print(f"{Decimal(x.numerator)/x.denominator:.12e}".replace("e+", "e"))
