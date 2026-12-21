from math import comb, gcd

MOD = 136101521


def value(k, i, j):
    x, y = 0, 1
    for r in range(1, j):
        if r == i:
            left = y
        x, y = y, (4*k+2)*y-x
    return k*(k+1)//2*left*y


def subtotal(i, j, limit):
    lo, hi = 0, 1
    while value(hi, i, j) <= limit:
        lo, hi = hi, hi*2
    while hi-lo > 1:
        mid = (hi+lo)//2
        if value(mid, i, j) <= limit:
            lo = mid
        else:
            hi = mid

    # Sum the Newton expansion of the degree-(i+j) polynomial.
    size = min(lo, i+j+1)
    row = [value(k, i, j) % MOD for k in range(1, size+1)]
    total = 0
    for r in range(size):
        total += comb(lo, r+1)*row[0]
        row = [(b-a) % MOD for a, b in zip(row, row[1:])]
    return total % MOD


def solve(limit):
    total = 0
    j = 2
    while value(1, 1, j) <= limit:
        for i in range(1, j):
            if gcd(i, j) == 1:
                total += subtotal(i, j, limit)
        j += 1
    return total % MOD


if __name__ == "__main__":
    print(solve(10**35))
