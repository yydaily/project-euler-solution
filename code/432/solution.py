from math import gcd, isqrt
import numpy as np

K = 510510
MOD = 10**9


def solve(n):
    limit = min(n, 5_000_000)
    # Sieve g(i) = phi(K*i)/phi(K), ignoring primes dividing K.
    g = np.arange(limit + 1, dtype=np.int64)
    rest = g.copy()
    for p in range(2, isqrt(limit) + 1):
        if rest[p] != p:
            continue
        if K % p:
            g[p::p] -= g[p::p] // p
        power = p
        while power <= limit:
            rest[power::power] //= p
            power *= p
    mask = (rest > 1) & (K % np.maximum(rest, 1) != 0)
    g[mask] -= g[mask] // rest[mask]
    small = g.cumsum() % MOD
    large = np.zeros(n // (limit + 1) + 1, dtype=np.int64)

    residues = np.arange(K + 1)
    prefix = (np.gcd(residues, K) == 1).cumsum()
    phi = int(prefix[-1])

    def coprime(x):
        return x // K * phi + prefix[x % K]

    indices = np.arange(1, isqrt(n) + 1, dtype=np.int64)
    valid = indices[(indices > 1) & (np.gcd(indices, K) == 1)]
    for i in range(len(large) - 1, 0, -1):
        # Starting at i = 1, only coprime multipliers d lead to i*d.
        if gcd(i, K) != 1:
            continue
        x = n // i
        root = isqrt(x)
        d = valid[:valid.searchsorted(root, side="right")]
        cut = d.searchsorted(x // (limit + 1), side="right")
        value = x * (x + 1) // 2
        value -= int(large[i*d[:cut]].sum() + small[x//d[cut:]].sum())
        # For d > root, group all d with the same quotient.
        end = x // (root + 1)
        bounds = coprime(x // indices[:end])
        counts = -np.diff(bounds, append=prefix[root])
        value -= int((counts % MOD * small[1:end+1] % MOD).sum())
        large[i] = value % MOD
    return int(large[1] if n > limit else small[n]) * phi % MOD


if __name__ == "__main__":
    print(f"{solve(10**11):09d}")
