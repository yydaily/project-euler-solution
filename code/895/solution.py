MOD = 989898989
INV3, INV6 = (MOD + 1) // 3, (MOD + 1) // 6


def triangle(n):
    return n * (n + 1) // 2 if n > 0 else 0


def solve(m):
    # Inverses for the diagonal recurrence.
    inv = [0, 1]
    for k in range(2, m//2 + 1):
        inv.append(-(MOD // k) * inv[MOD % k] % MOD)

    # W[2k] comes from two adjacent diagonal coefficients.
    ways = [0] * (m + 2)
    prev, curr = 0, 1
    for k in range(1, m//2 + 1):
        nxt = (10*(2*k-1)*curr - 64*(k-1)*prev) * inv[k] % MOD
        ways[2*k] = (nxt - 4*curr) * INV6 % MOD
        if k >= 2:
            ways[2*k-1] = (ways[2*k] - 4*ways[2*k-2]) * INV3 % MOD
        prev, curr = curr, nxt

    total = mixed = 0
    base = [0, 0]
    excess = [0, 0]
    for u in range(1, m):
        total = (2*total + triangle(u)) % MOD
        for c in range(2):
            base[c] = (2*base[c] + 2*triangle(u-c) + u*u) % MOD
        excess.append((2*excess[u-1] + triangle(u-1)) % MOD)
        s = m-1-u
        c = 1 - s % 2
        mixed = (mixed + ways[s] * (base[c] - excess[u+c])) % MOD

    return 6 * (total + mixed) % MOD


if __name__ == "__main__":
    print(solve(9898))
