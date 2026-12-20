from numba import njit

MOD = 1_000_000_007


@njit
def scaled(n):
    prev, cur = 1, 3
    cat = fact = 1
    for i in range(2, n):
        new_cat = (4*i - 6) * cat % MOD
        value = (4*cur + (i-1)*prev - 2*cat) % MOD
        prev, cur = cur, (i*value - 4*new_cat) % MOD
        cat = new_cat
        fact = fact * i % MOD
    return cur, fact


def solve(n):
    if n == 1:
        return 1
    cur, fact = scaled(n)
    return cur * pow(fact, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(10**8))
