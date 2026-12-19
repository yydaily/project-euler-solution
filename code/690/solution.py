MOD = 10**9+7


def solve(n):
    # Decorations of a spine vertex: partitions of the other vertices.
    a = [0]*(n+1)
    a[1] = 1
    for d in range(1, n):
        for i in range(d+1, n+1):
            a[i] = (a[i]+a[i-d]) % MOD

    end = [0]+[(x-1) % MOD for x in a[1:]]
    half = [0]*(n+1)
    divisor = [0]*(n+1)
    forest = [1]+[0]*n
    for i in range(1, n+1):
        half[i] = (end[i]+sum(a[j]*half[i-j] for j in range(1, i))) % MOD
        oriented = sum(end[j]*half[i-j] for j in range(1, i))
        fixed = half[i//2] if i % 2 == 0 else 0
        fixed += sum(half[j]*a[i-2*j] for j in range(1, (i+1)//2))
        small = 1+max(0, (i-2)//2)
        center = end[i]-max(0, i-2)
        trees = (small+center+(oriented+fixed)*500000004) % MOD
        for j in range(i, n+1, i):
            divisor[j] = (divisor[j]+i*trees) % MOD
        forest[i] = sum(divisor[j]*forest[i-j] for j in range(1, i+1)) % MOD
        forest[i] = forest[i]*pow(i, -1, MOD) % MOD
    return forest[n]


if __name__ == "__main__":
    print(solve(2019))
