from math import isqrt

MOD = 10**9


def solve(n):
    composite = bytearray(n+1)
    weights = {2: 1}
    singles = 0
    for p in range(2, n+1):
        if composite[p]:
            continue
        if p > isqrt(n):
            singles += 1
            continue
        for j in range(p*p, n+1, p):
            composite[j] = 1
        e, power = 1, p
        while power*p <= n:
            e += 1
            power *= p
        nxt = {}
        for v, w in weights.items():
            reduced = pow(v, e, MOD)
            full = reduced*v % MOD
            nxt[full] = (nxt.get(full, 0) + w) % MOD
            nxt[reduced] = (nxt.get(reduced, 0) - w) % MOD
        weights = nxt

    # Coefficients of (z-1)^singles from exact binomial coefficients.
    coeff = []
    value = 1
    for k in range(singles+1):
        coeff.append((-value if (singles-k) % 2 else value) % MOD)
        value = value*(singles-k)//(k+1)
    total = 0
    for v, w in weights.items():
        subtotal = 0
        for c in coeff:
            subtotal += c*v
            v = v*v % MOD
        total += w*subtotal
    return total % MOD


if __name__ == "__main__":
    print(solve(50000))
