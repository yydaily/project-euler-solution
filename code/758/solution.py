MOD = 1_000_000_007


def quotient(u, v):
    q, r = divmod(u, v)
    base = pow(2, v, MOD)
    block = 1
    total = 0
    while q:
        if q & 1:
            total = (total * base + block) % MOD
        block = block * (1 + base) % MOD
        base = base * base % MOD
        q //= 2
    return pow(2, r, MOD) * total % MOD


def pours(u, v):
    # Capacities 2**u - 1 and 2**v - 1, u > v, gcd(u, v) = 1.
    a = b = 1
    while v > 1:
        a, b = b, (a + quotient(u, v) * b) % MOD
        u, v = v, u % v
    return 2 * (b - 1) % MOD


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
