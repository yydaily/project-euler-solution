MOD = 10**9 + 7


def solve(a, b):
    factor = [0]*(b+1)
    for p in range(2, b+1):
        if not factor[p]:
            for j in range(p, b+1, p):
                factor[j] = p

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
