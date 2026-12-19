from numba import njit

MOD = 1008691207


@njit
def solve(n):
    factorial = total = 1
    for i in range(1, n):
        factorial = factorial*i % MOD
        total += factorial
        if total >= MOD:
            total -= MOD
    return ((n-3)*total+2) % MOD


if __name__ == "__main__":
    print(solve(10**8))
