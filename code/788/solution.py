MOD = 10**9 + 7


def solve(n):
    inv = [1]*(n//2+1)
    count = total = 0
    tie = 1
    for length in range(1, n+1):
        if length % 2:
            count = (10*count + tie) % MOD
        else:
            m = length//2
            if m > 1:
                inv[m] = MOD - MOD//m*inv[MOD % m] % MOD
            half = tie * (9*(2*m-1)) % MOD * inv[m] % MOD
            tie = 2*half % MOD
            count = (10*count - half) % MOD
        total = (total + 9*count) % MOD
    return total


if __name__ == "__main__":
    print(solve(2022))
