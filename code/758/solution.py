MOD = 1_000_000_007


def geometric(base, q):
    block, total = 1, 0
    while q:
        if q & 1:
            total = (total * base + block) % MOD
        block = block * (1 + base) % MOD
        base = base * base % MOD
        q //= 2
    return total


def quotient(u, v):
    q, r = divmod(u, v)
    return pow(2, r, MOD) * geometric(pow(2, v, MOD), q) % MOD


def lift(u, v):
    # Return 2**u, 2**v and the two coefficients of the final count.
    if v == 1:
        return pow(2, u, MOD), 2, 0, 1
    q, r = divmod(u, v)
    x, y, a, b = lift(v, r)
    quot = y * geometric(x, q) % MOD
    return (quot*(x-1)+y) % MOD, x, b, (a+quot*b) % MOD


def pours(u, v):
    _, _, a, b = lift(u, v)
    return 2 * (a+b-1) % MOD


def solve(limit):
    prime = [True] * limit
    powers = []
    total = 0
    for p in range(2, limit):
        if prime[p]:
            for j in range(p*p, limit, p):
                prime[j] = False
            u = p**5
            total += sum(pours(u, v) for v in powers)
            powers.append(u)
    return total % MOD


if __name__ == "__main__":
    print(solve(1000))
