MOD = 1_000_000_007


def solve(n):
    inv = [0]*(n+1)
    inv[1] = 1
    total = 0
    for k in range(2, n+1):
        # MOD = q*k+r gives inv(k) = -q*inv(r) modulo MOD.
        q, r = divmod(MOD, k)
        inv[k] = -q*inv[r] % MOD
        a = (1-k*k) % MOD
        total += a*(1-pow(a, n, MOD))*inv[k]**2 % MOD
    return total % MOD


if __name__ == "__main__":
    print(solve(10**6))
