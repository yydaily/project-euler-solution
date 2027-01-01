from numba import njit

MOD = 10**9 + 7


@njit
def products(n, step=1):
    top = bottom = 1
    for i in range(1, n//step + 1):
        top = top * (2*n + 1 - step*i) % MOD
        bottom = bottom * i % MOD
    return top, bottom


def solve(n):
    top, bottom = products(n, 2)
    top = top * pow(2, (n+1)//2, MOD) % MOD
    equal = top * pow(bottom * (n + 1), -1, MOD) % MOD
    skew = equal * 3*n * pow(n + 2, -1, MOD) % MOD
    return (equal**2 + skew**2) % MOD


if __name__ == "__main__":
    print(solve(100000000))
