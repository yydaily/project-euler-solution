from math import comb, factorial

MOD = 1_000_000_007


def solve(n):
    groups, trios = n//4, n//3
    fact = [factorial(i) % MOD for i in range(n+1)]
    free = [pow(6**w*fact[w], -1, MOD) for w in range(trios+1)]
    coeff = [1]+[0]*(2*groups)
    total = 0
    for k in range(groups+1):
        t = groups-k
        weight = comb(groups, t)*pow(8, t, MOD) % MOD
        # coeff[d] is the coefficient of x^d in (1-6x+3x^2)^k.
        for d in range(min(2*k, trios-t)+1):
            singles = n-3*t-2*d
            total += weight*coeff[d]*fact[singles]*free[trios-d-t]
        if k < groups:
            for d in range(2*k+2, 0, -1):
                extra = 3*coeff[d-2] if d >= 2 else 0
                coeff[d] = (coeff[d]-6*coeff[d-1]+extra) % MOD
    return total % MOD


if __name__ == "__main__":
    print(solve(600))
