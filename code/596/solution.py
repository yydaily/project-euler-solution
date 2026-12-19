from numba import njit

MOD = 1_000_000_007


@njit
def divisor_sum(x, root):
    total = 0
    for i in range(1, root+1):
        q = (x//i) % MOD
        total = (total + i*q + q*(q+1)//2) % MOD
    return (total - root*(root+1)//2 % MOD * root) % MOD


def solve(r):
    return (1 + 8*(divisor_sum(r*r, r) - 4*divisor_sum(r*r//4, r//2))) % MOD


if __name__ == "__main__":
    print(solve(10**8))
