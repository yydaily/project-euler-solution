from math import isqrt

MOD = 10**9 + 7


def solve(a, b):
    factor = [0]*(b+1)
    rank = 0
    covered = True
    for p in range(2, b+1):
        if not factor[p]:
            for j in range(p, b+1, p):
                factor[j] = p
            lo, hi = (a-1)//p, b//p
            if hi > lo:
                rank += 1
                if p <= hi and isqrt(hi)**2 <= lo:
                    covered = False

    # Small primes have singleton rows. Each larger prime adds its own pivot.
    if covered:
        return (pow(2, b-a+1-rank, MOD)-1) % MOD

    basis = {}
    for x in range(a, b+1):
        row = set()
        while x > 1:
            p = factor[x]
            row ^= {p}
            x //= p
        while row:
            p = max(row)
            if p not in basis:
                basis[p] = row
                break
            row ^= basis[p]

    return (pow(2, b-a+1-len(basis), MOD)-1) % MOD


if __name__ == "__main__":
    print(solve(10**6, 1234567))
