def solve(n):
    weight = 0
    for k in range(1, n + 1):
        r, c = divmod(k*k - 1, n)
        weight += 4 - (r == 0) - (r == n-1) - (c == 0) - (c == n-1)
    degree = 4*n*(n-1)
    return ((weight+n)/(degree+n*n) + weight/degree) / 2


if __name__ == "__main__":
    print(f"{solve(1000):.12f}")
