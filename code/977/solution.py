MOD = 10**9 + 7


def solve(n):
    total = 0
    for d in range(1, n+1):
        q, r = divmod(n-1, d)
        a = pow(q, d-1-r, MOD)*pow(q+1, r+1, MOD) % MOD
        total += (1+q*q)*a
    # Sum j^(d+1) over d*j < n in the other order.
    total -= 2*(n-1)
    for j in range(2, n):
        limit = (n-1)//j
        series = (pow(j, limit, MOD)-1)*pow(j-1, -1, MOD) % MOD
        total -= 2*j*j*series
    return total % MOD


if __name__ == "__main__":
    print(solve(1000000))
