MOD = 987_898_789
PERIOD = MOD - 1
BLOCK = 1 << 15


def tables():
    # U_0 = 0, U_1 = 1 and T(n) = U_(n+1).
    low = [0, 1]
    for _ in range(BLOCK):
        low.append((10*low[-1] + low[-2]) % MOD)
    high = [(0, 1)]
    for _ in range(PERIOD // BLOCK):
        a, b = high[-1]
        high.append(((a*low[BLOCK-1] + b*low[BLOCK]) % MOD,
                     (a*low[BLOCK] + b*low[BLOCK+1]) % MOD))
    return low, high


def solve(limit):
    low, high = tables()
    ways = [0] * (limit+1)
    for d in range(limit, 0, -1):
        odd = (limit//d + 1)//2
        ways[d] = odd*odd - sum(ways[3*d::2*d])

    # Mixed parity after removing gcd(a,b) gives 10 for odd c, 1 for even c.
    mixed = limit*limit - sum(ways)
    total = mixed * (10*((limit+1)//2) + limit//2)
    for c in range(1, limit+1):
        power = 1
        for d in range(1, limit+1):
            power = power*c % PERIOD
            i, j = divmod(power, BLOCK)
            a, b = high[i]
            term = (a*low[j] + b*low[j+1]) % MOD
            total += ways[d]*term
    return total % MOD


if __name__ == "__main__":
    print(solve(2000))
