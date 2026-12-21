MOD = 10**9+7
# Rows multiply sigma_1, sigma_3, ..., sigma_11 in ascending powers of M.
COEFF = (
    (24185, -725550, 5804400, -17413200, 20895840, -8358336),
    (604625, -7255500, 26119800, -34826400, 14925600),
    (1692950, -10157700, 17413200, -8706600),
    (1209250, -3627750, 2418500),
    (266035, -319242),
    (15925,),
)


def tau_table(n):
    tau = [0]*(n+1)
    tau[1] = 1
    for r in range(1, n):
        j, t, total = 1, 1, 0
        while t <= r:
            term = (9*t-r)*(2*j+1)*tau[r+1-t]
            total += -term if j % 2 else term
            j += 1
            t += j
        tau[r+1] = total*pow(r, -1, MOD) % MOD
    return tau


def solve(n):
    tau = tau_table(n)
    sigma = [1]*6
    composite = bytearray(n+1)
    m = delta = 1
    for p in range(2, n+1):
        if composite[p]:
            continue
        for j in range(p*p, n+1, p):
            composite[j] = 1
        e, q = 0, n//p
        while q:
            e += q
            q //= p
        m = m*pow(p, e, MOD) % MOD
        for i in range(6):
            base = pow(p, 2*i+1, MOD)
            s = 1
            for _ in range(e):
                s = (s*base+1) % MOD
            sigma[i] = sigma[i]*s % MOD
        a, b = 0, 1
        p11 = pow(p, 11, MOD)
        for _ in range(e):
            a, b = b, (tau[p]*b-p11*a) % MOD
        delta = delta*b % MOD

    total = -32*delta
    for s, row in zip(sigma, COEFF):
        v = 0
        for c in reversed(row):
            v = (v*m+c) % MOD
        total += s*v
    return total*pow(501500160, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(10000))
