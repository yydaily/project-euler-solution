from math import comb


def solve(n):
    mod = 1_000_000_033
    choose = [[comb(i, j) % mod for j in range(i+1)] for i in range(n+1)]
    pow2 = [1]
    for _ in range(n*n):
        pow2.append(2 * pow2[-1] % mod)
    connected = [[0]*(n+1) for _ in range(n+1)]
    connected[1][0] = 1
    for m in range(1, n+1):
        for k in range(1, m+1):
            value = pow2[m*k]
            for i in range(1, m+1):
                # When i == m, the term j == k is the unknown itself.
                row = connected[i]
                subtotal = sum(choose[k][j] * row[j] * pow2[(m-i)*(k-j)]
                               for j in range(k + (i < m)))
                value -= choose[m-1][i-1] * subtotal
            connected[m][k] = connected[k][m] = value % mod
    return sum(sum(row[1:]) for row in connected[1:]) % mod


if __name__ == "__main__":
    print(solve(100))
