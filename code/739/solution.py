from numba import njit

MOD = 1_000_000_007


@njit
def scaled(n):
    # At step i, lag = (i-1)*R[i-2] and neg_cat = -U[i-1] modulo MOD.
    lag, cur = 1, 3
    neg_cat, fact = MOD-1, 1
    for i in range(2, n):
        next_cur = (i*(4*cur+lag)+(18*i-24)*neg_cat) % MOD
        lag, cur = i*cur % MOD, next_cur
        neg_cat = (4*i-6)*neg_cat % MOD
        fact = fact*i % MOD
    return cur, fact


def solve(n):
    if n == 1:
        return 1
    cur, fact = scaled(n)
    return cur * pow(fact, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(10**8))
